package dht

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	adht "github.com/anacrolix/dht/v2"
	"github.com/anacrolix/torrent"
	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/events"
	"github.com/draatman/bitmagnet-extended/internal/geoip"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

type Config struct {
	BootstrapNodes  []string
	ListenAddr      string
	ListenPort      int
	EnableIPv6      bool
	RateLimit       int
	MaxPeerConns    int
	MetadataWorkers int
	MetadataTimeout time.Duration
	DB              *database.DB
	Store           *storage.Storage
	Geo             *geoip.Lookup
	Logger          *zap.SugaredLogger
	Events          *events.Broker
}

type metadataJob struct {
	hash  string
	peers []torrent.PeerInfo
}

type Crawler struct {
	cfg        Config
	servers    []*adht.Server
	peerClient *torrent.Client
	ctx        context.Context
	cancel     context.CancelFunc
	stop       chan struct{}
	stopOnce   sync.Once
	wg         sync.WaitGroup
	jobs       chan metadataJob

	seenMu    sync.Mutex
	seen      map[string]time.Time
	observed  map[string]struct{}
	metadata  map[string]time.Time
	startTime time.Time
	stats     statsCounters
}

func New(cfg Config) (*Crawler, error) {
	if cfg.DB == nil || cfg.Store == nil {
		return nil, fmt.Errorf("database and storage are required")
	}
	if cfg.Logger == nil {
		cfg.Logger = zap.NewNop().Sugar()
	}
	if cfg.RateLimit < 1 {
		cfg.RateLimit = 100
	}
	if cfg.MaxPeerConns < 1 {
		cfg.MaxPeerConns = 100
	}
	if cfg.MetadataWorkers < 1 {
		cfg.MetadataWorkers = 4
	}
	if cfg.MetadataTimeout <= 0 {
		cfg.MetadataTimeout = 30 * time.Second
	}
	c := &Crawler{cfg: cfg, stop: make(chan struct{}), jobs: make(chan metadataJob, 256), startTime: time.Now(),
		seen: make(map[string]time.Time), observed: make(map[string]struct{}), metadata: make(map[string]time.Time)}
	limiter := rate.NewLimiter(rate.Limit(cfg.RateLimit), cfg.RateLimit)
	if err := c.addDHTServer("udp4", net.JoinHostPort(cfg.ListenAddr, fmt.Sprint(cfg.ListenPort)), limiter); err != nil {
		return nil, err
	}
	ipv6 := false
	if cfg.EnableIPv6 {
		if err := c.addDHTServer("udp6", net.JoinHostPort("::", fmt.Sprint(cfg.ListenPort)), limiter); err != nil {
			cfg.Logger.Warnf("IPv6 DHT unavailable: %v", err)
		} else {
			ipv6 = true
		}
	}
	clientCfg := torrent.NewDefaultClientConfig()
	clientCfg.NoDHT = true
	clientCfg.DisableTrackers = true
	clientCfg.DisableUTP = true
	clientCfg.NoUpload = true
	clientCfg.NoDefaultPortForwarding = true
	clientCfg.DisableIPv6 = !ipv6
	clientCfg.ListenPort = cfg.ListenPort
	clientCfg.ListenHost = func(network string) string {
		if network == "tcp6" {
			return "::"
		}
		return cfg.ListenAddr
	}
	clientCfg.TotalHalfOpenConns = cfg.MaxPeerConns
	clientCfg.HalfOpenConnsPerTorrent = max(2, cfg.MaxPeerConns/10)
	clientCfg.EstablishedConnsPerTorrent = cfg.MaxPeerConns
	clientCfg.TorrentPeersHighWater = cfg.MaxPeerConns
	clientCfg.TorrentPeersLowWater = min(20, cfg.MaxPeerConns)
	clientCfg.DataDir = filepath.Join(os.TempDir(), "bitmagnet-extended-metadata")
	var err error
	c.peerClient, err = torrent.NewClient(clientCfg)
	if err != nil {
		c.closeServers()
		return nil, fmt.Errorf("start peer listener: %w", err)
	}
	cfg.Logger.Infof("DHT initialized: ipv4=%s ipv6=%t tcp=%d qps_limit=%d", c.servers[0].Addr(), ipv6, cfg.ListenPort, cfg.RateLimit)
	return c, nil
}

func (c *Crawler) addDHTServer(network, address string, limiter *rate.Limiter) error {
	conn, err := net.ListenPacket(network, address)
	if err != nil {
		return fmt.Errorf("listen %s %s: %w", network, address, err)
	}
	serverCfg := adht.NewDefaultServerConfig()
	serverCfg.Conn = conn
	serverCfg.SendLimiter = limiter
	serverCfg.StartingNodes = func() ([]adht.Addr, error) { return adht.ResolveHostPorts(c.cfg.BootstrapNodes) }
	serverCfg.OnQuery = c.onQuery
	serverCfg.OnAnnouncePeer = c.onAnnouncePeer
	server, err := adht.NewServer(serverCfg)
	if err != nil {
		conn.Close()
		return fmt.Errorf("create DHT server: %w", err)
	}
	c.servers = append(c.servers, server)
	return nil
}

func (c *Crawler) Start(ctx context.Context) error {
	c.ctx, c.cancel = context.WithCancel(ctx)
	c.wg.Add(3 + c.cfg.MetadataWorkers)
	go c.runStats(c.ctx)
	go c.runBootstrap(c.ctx)
	go c.runCrawl(c.ctx)
	for i := 0; i < c.cfg.MetadataWorkers; i++ {
		go c.runMetadataWorker(c.ctx)
	}
	c.wg.Wait()
	return nil
}

func (c *Crawler) Stop(ctx context.Context) {
	c.stopOnce.Do(func() {
		close(c.stop)
		if c.cancel != nil {
			c.cancel()
		}
		c.closeServers()
		if c.peerClient != nil {
			c.peerClient.Close()
		}
	})
	done := make(chan struct{})
	go func() { c.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		c.cfg.Logger.Warn("DHT shutdown timed out")
	}
	c.cfg.Logger.Info("DHT crawler stopped")
}

func (c *Crawler) closeServers() {
	for _, s := range c.servers {
		s.Close()
	}
}

func (c *Crawler) runBootstrap(ctx context.Context) {
	defer c.wg.Done()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		for _, server := range c.servers {
			if _, err := server.Bootstrap(); err != nil {
				c.cfg.Logger.Debugf("bootstrap: %v", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-ticker.C:
		}
	}
}
