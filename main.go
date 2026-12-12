package main

import (
	"context"
	"flag"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/draatman/bitmagnet-extended/internal/api"
	"github.com/draatman/bitmagnet-extended/internal/config"
	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/dht"
	"github.com/draatman/bitmagnet-extended/internal/geoip"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"github.com/draatman/bitmagnet-extended/internal/webui"
	"go.uber.org/zap"
)

var (
	configPath = flag.String("config", "config.yaml", "Path to configuration file")
	version    = "1.0.0-extended"
)

func main() {
	flag.Parse()

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync()

	sugar := logger.Sugar()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		sugar.Fatalf("failed to load config: %v", err)
	}

	sugar.Infof("bitmagnet-extended v%s starting", version)

	// Initialize SQLite WAL database
	db, err := database.New(cfg.Database.Path)
	if err != nil {
		sugar.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.Migrate(); err != nil {
		sugar.Fatalf("failed to run migrations: %v", err)
	}

	// Initialize GeoIP lookup
	var geo *geoip.Lookup
	if cfg.GeoIP.CityDB != "" || cfg.GeoIP.ASN != "" {
		geo, err = geoip.New(cfg.GeoIP.CityDB, cfg.GeoIP.ASN)
		if err != nil {
			sugar.Warnf("failed to initialize GeoIP: %v", err)
		}
	}

	// Initialize sharded torrent storage
	store, err := storage.New(cfg.Storage.Path, cfg.Storage.Shards)
	if err != nil {
		sugar.Fatalf("failed to initialize storage: %v", err)
	}

	// Initialize DHT crawler
	dhtCrawler, err := dht.New(dht.Config{
		BootstrapNodes:   cfg.DHT.BootstrapNodes,
		ListenAddr:       cfg.DHT.ListenAddr,
		ListenPort:       cfg.DHT.ListenPort,
		EnableIPv6:       cfg.DHT.EnableIPv6,
		RateLimit:        cfg.DHT.RateLimit,
		DB:               db,
		Store:            store,
		Geo:              geo,
		Logger:           sugar,
	})
	if err != nil {
		sugar.Fatalf("failed to create DHT crawler: %v", err)
	}

	// Initialize REST API
	apiServer := api.New(api.Config{
		DB:      db,
		Store:   store,
		Geo:     geo,
		Logger:  sugar,
		BaseURL: cfg.API.BaseURL,
	})

	// Initialize Web UI
	webServer := webui.New(webui.Config{
		ListenAddr: cfg.WebUI.ListenAddr,
		ListenPort: cfg.WebUI.ListenPort,
		DB:         db,
		Store:      store,
		Geo:        geo,
		Logger:     sugar,
		API:        apiServer,
	})

	// Start all components
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Start DHT crawler
	go func() {
		if err := dhtCrawler.Start(ctx); err != nil && err != context.Canceled {
			sugar.Fatalf("DHT crawler error: %v", err)
		}
	}()

	// Start Web UI + API server
	go func() {
		if err := webServer.Start(ctx); err != nil && err != context.Canceled {
			sugar.Fatalf("web server error: %v", err)
		}
	}()

	sugar.Infof("bitmagnet-extended v%s running", version)
	sugar.Infof("Web UI: http://%s:%d", cfg.WebUI.ListenAddr, cfg.WebUI.ListenPort)
	sugar.Infof("DHT: %s:%d (IPv6=%v)", cfg.DHT.ListenAddr, cfg.DHT.ListenPort, cfg.DHT.EnableIPv6)

	// Wait for shutdown signal
	<-ctx.Done()
	sugar.Info("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dhtCrawler.Stop(shutdownCtx)
	webServer.Stop(shutdownCtx)

	sugar.Info("shutdown complete")
}