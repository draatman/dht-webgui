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
	"github.com/draatman/bitmagnet-extended/internal/events"
	"github.com/draatman/bitmagnet-extended/internal/geoip"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"github.com/draatman/bitmagnet-extended/internal/tracker"
	"github.com/draatman/bitmagnet-extended/internal/webui"
	"go.uber.org/zap"
)

var configPath = flag.String("config", "config.yaml", "Path to configuration file")

const version = "1.1.0-beta"

func main() {
	flag.Parse()
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer logger.Sync()
	sugar := logger.Sugar()
	cfg, err := config.Load(*configPath)
	if err != nil {
		sugar.Fatalf("load config: %v", err)
	}
	sugar.Infof("bitmagnet-extended v%s starting", version)
	db, err := database.New(cfg.Database.Path)
	if err != nil {
		sugar.Fatalf("database: %v", err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		sugar.Fatalf("migrate database: %v", err)
	}
	geo, geoErr := geoip.New(cfg.GeoIP.CityDB, cfg.GeoIP.ASN)
	if geoErr != nil {
		sugar.Warnf("GeoIP partially unavailable: %v", geoErr)
	}
	if geo != nil {
		defer geo.Close()
	}
	store, err := storage.New(cfg.Storage.Path, cfg.Storage.Shards)
	if err != nil {
		sugar.Fatalf("storage: %v", err)
	}
	broker := events.NewBroker(256)
	defer broker.Close()
	crawler, err := dht.New(dht.Config{BootstrapNodes: cfg.DHT.BootstrapNodes, ListenAddr: cfg.DHT.ListenAddr, ListenPort: cfg.DHT.ListenPort,
		EnableIPv6: cfg.DHT.EnableIPv6, RateLimit: cfg.DHT.RateLimit, MaxPeerConns: cfg.DHT.MaxPeerConns, MetadataWorkers: cfg.DHT.MetadataWorkers,
		MetadataTimeout: time.Duration(cfg.DHT.MetadataTimeoutSeconds) * time.Second, DB: db, Store: store, Geo: geo, Logger: sugar, Events: broker})
	if err != nil {
		sugar.Fatalf("DHT crawler: %v", err)
	}
	apiServer := api.New(api.Config{DB: db, Store: store, Logger: sugar, Resolver: crawler, LiveStats: crawler.StatsSnapshot})
	webServer := webui.New(webui.Config{ListenAddr: cfg.WebUI.ListenAddr, ListenPort: cfg.WebUI.ListenPort, Logger: sugar, API: apiServer, Events: broker})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if cfg.Tracker.Enabled {
		scraper := tracker.New(tracker.Config{URLs: cfg.Tracker.URLs, Interval: time.Duration(cfg.Tracker.IntervalMinutes) * time.Minute,
			Timeout: time.Duration(cfg.Tracker.TimeoutSeconds) * time.Second, DB: db, Logger: sugar, Events: broker})
		go scraper.Start(ctx)
	}
	errCh := make(chan error, 2)
	go func() { errCh <- crawler.Start(ctx) }()
	go func() { errCh <- webServer.Start(ctx) }()
	sugar.Infof("Web UI: http://%s:%d", cfg.WebUI.ListenAddr, cfg.WebUI.ListenPort)
	sugar.Infof("DHT UDP and BitTorrent TCP port: %d (IPv6=%t)", cfg.DHT.ListenPort, cfg.DHT.EnableIPv6)
	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil && err != context.Canceled {
			sugar.Errorf("component stopped: %v", err)
		}
		stop()
	}
	sugar.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	crawler.Stop(shutdownCtx)
	webServer.Stop(shutdownCtx)
	sugar.Info("shutdown complete")
}
