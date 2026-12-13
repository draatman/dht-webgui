package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsAndExplicitFalse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("dht:\n  enable_ipv6: false\ntracker:\n  enabled: false\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DHT.EnableIPv6 || cfg.Tracker.Enabled {
		t.Fatal("explicit false was overwritten")
	}
	if cfg.DHT.ListenPort != 6881 || cfg.WebUI.ListenAddr != "127.0.0.1" || cfg.Storage.Shards != 5 {
		t.Fatalf("defaults missing: %+v", cfg)
	}
}
