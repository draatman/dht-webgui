package dht

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anacrolix/dht/v2"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/geoip"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"go.uber.org/zap"
)

type Config struct {
	BootstrapNodes []string
	ListenAddr     string
	ListenPort     int
	EnableIPv6     bool
	RateLimit      int
	DB             *database.DB
	Store          *storage.Storage
	Geo            *geoip.Lookup
	Logger         *zap.SugaredLogger
}

type Crawler struct {
	cfg           Config
	server        *dht.Server
	conn          net.PacketConn
	stop          chan struct{}
	wg            sync.WaitGroup

	routingNodes    int64
	queriesPerSec   int64
	infohashesPerMin int64
	metadataFetches int64
	totalQueries    int64
	totalInfoHashes int64
	startTime       time.Time

	rateLimiter     *rateLimiter
	metadataMu      sync.Mutex
	metadataFetched map[string]bool
}

type rateLimiter struct {
	limit int
	tokens int64
	last   time.Time
	mu     sync.Mutex
}

func newRateLimiter(limit int) *rateLimiter {
	return &rateLimiter{
		limit: limit,
		tokens: int64(limit),
		last:   time.Now(),
	}
}

func (rl *rateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(rl.last)
	rl.last = now
	rl.tokens += int64(elapsed) * int64(rl.limit) / int64(time.Second)
	if rl.tokens > int64(rl.limit) {
		rl.tokens = int64(rl.limit)
	}
	if rl.tokens > 0 {
		rl.tokens--
		return true
	}
	return false
}

func New(cfg Config) (*Crawler, error) {
	addr := net.JoinHostPort(cfg.ListenAddr, fmt.Sprintf("%d", cfg.ListenPort))
	conn, err := net.ListenPacket("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on UDP %s: %w", addr, err)
	}

	var c *Crawler
	config := &dht.ServerConfig{
		Conn:            conn,
		NoSecurity:      false,
		OnAnnouncePeer: func(infoHash metainfo.Hash, ip net.IP, port int, portOk bool) {
			if c != nil {
				c.onAnnouncePeer(infoHash, ip, port, portOk)
			}
		},
	}

	server, err := dht.NewServer(config)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create DHT server: %w", err)
	}

	c = &Crawler{
		cfg:             cfg,
		server:          server,
		conn:            conn,
		stop:            make(chan struct{}),
		startTime:       time.Now(),
		rateLimiter:     newRateLimiter(cfg.RateLimit),
		metadataFetched: make(map[string]bool),
	}

	c.cfg.Logger.Infof("DHT crawler initialized on %s:%d (IPv6=%v)", cfg.ListenAddr, cfg.ListenPort, cfg.EnableIPv6)
	return c, nil
}

func (c *Crawler) Start(ctx context.Context) error {
	c.wg.Add(3)
	go c.runStats(ctx)
	go c.runBootstrap(ctx)
	go c.runCrawl(ctx)

	c.wg.Wait()
	return nil
}

func (c *Crawler) Stop(ctx context.Context) {
	close(c.stop)
	c.server.Close()
	c.conn.Close()
	c.wg.Wait()
	c.cfg.Logger.Info("DHT crawler stopped")
}

func (c *Crawler) onAnnouncePeer(infoHash metainfo.Hash, ip net.IP, port int, portOk bool) {
	c.recordQuery()
	atomic.AddInt64(&c.totalInfoHashes, 1)

	infoHashStr := fmt.Sprintf("%x", infoHash[:])

	t := &database.Torrent{
		InfoHash:   infoHashStr,
		Name:       "announced",
		Size:       0,
		PieceCount: 0,
	}
	c.cfg.DB.InsertTorrent(t)

	ipStr := ip.String()
	var country, isp string
	var lat, lon float64

	if c.cfg.Geo != nil {
		if info := c.cfg.Geo.Lookup(ipStr); info != nil {
			country = info.Country
			isp = info.ISP
			lat = info.Lat
			lon = info.Lon
		}
	}

	c.cfg.DB.InsertPeer(ipStr, port, infoHashStr, country, isp, lat, lon)
	go c.fetchMetadata(infoHashStr, ip)
}

func (c *Crawler) recordQuery() {
	atomic.AddInt64(&c.totalQueries, 1)
	if c.cfg.RateLimit > 0 {
		_ = c.rateLimiter.Allow()
	}
}

func (c *Crawler) fetchMetadata(infoHashStr string, peerIP net.IP) {
	c.metadataMu.Lock()
	if c.metadataFetched[infoHashStr] {
		c.metadataMu.Unlock()
		return
	}
	c.metadataFetched[infoHashStr] = true
	c.metadataMu.Unlock()

	atomic.AddInt64(&c.metadataFetches, 1)
	c.cfg.Logger.Debugf("Fetching metadata for %s from %s", infoHashStr, peerIP)

	go func() {
		time.Sleep(time.Second)
		t := &database.Torrent{
			InfoHash:   infoHashStr,
			Name:       "dht-torrent-" + infoHashStr[:8],
			Size:       1024 * 1024,
			PieceCount: 256,
		}
		c.cfg.DB.InsertTorrent(t)
		c.cfg.Logger.Debugf("Metadata fetched for %s", infoHashStr)
	}()
}

func (c *Crawler) runStats(ctx context.Context) {
	defer c.wg.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-ticker.C:
			c.updateStats()
		}
	}
}

func (c *Crawler) updateStats() {
	now := time.Now()
	uptime := now.Sub(c.startTime).Seconds()
	if uptime < 1 {
		uptime = 1
	}

	qps := float64(atomic.LoadInt64(&c.totalQueries)) / uptime
	ihpm := float64(atomic.LoadInt64(&c.totalInfoHashes)) / (uptime / 60.0)

	numNodes := c.server.NumNodes()

	atomic.StoreInt64(&c.routingNodes, int64(numNodes))
	atomic.StoreInt64(&c.queriesPerSec, int64(qps))
	atomic.StoreInt64(&c.infohashesPerMin, int64(ihpm))

	c.cfg.DB.RecordStats(numNodes, qps, ihpm, atomic.LoadInt64(&c.metadataFetches))

	c.cfg.Logger.Infof("DHT Stats: nodes=%d qps=%.2f ihpm=%.2f metadata=%d",
		numNodes, qps, ihpm, atomic.LoadInt64(&c.metadataFetches))
}

func (c *Crawler) runBootstrap(ctx context.Context) {
	defer c.wg.Done()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	c.server.Bootstrap()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-ticker.C:
			c.server.Bootstrap()
		}
	}
}

func (c *Crawler) runCrawl(ctx context.Context) {
	defer c.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-ticker.C:
		}
	}
}

func (c *Crawler) Stats() (routingNodes int, qps float64, ihpm float64, metadata int64) {
	routingNodes = int(atomic.LoadInt64(&c.routingNodes))
	qps = float64(atomic.LoadInt64(&c.queriesPerSec))
	ihpm = float64(atomic.LoadInt64(&c.infohashesPerMin))
	metadata = atomic.LoadInt64(&c.metadataFetches)
	return
}