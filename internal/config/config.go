package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	DHT      DHTConfig      `yaml:"dht"`
	Storage  StorageConfig  `yaml:"storage"`
	GeoIP    GeoIPConfig    `yaml:"geoip"`
	Tracker  TrackerConfig  `yaml:"tracker"`
	WebUI    WebUIConfig    `yaml:"webui"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}
type DHTConfig struct {
	BootstrapNodes         []string `yaml:"bootstrap_nodes"`
	ListenAddr             string   `yaml:"listen_addr"`
	ListenPort             int      `yaml:"listen_port"`
	EnableIPv6             bool     `yaml:"enable_ipv6"`
	RateLimit              int      `yaml:"rate_limit"`
	MaxPeerConns           int      `yaml:"max_peer_conns"`
	MetadataWorkers        int      `yaml:"metadata_workers"`
	MetadataTimeoutSeconds int      `yaml:"metadata_timeout_seconds"`
}
type StorageConfig struct {
	Path   string `yaml:"path"`
	Shards int    `yaml:"shards"`
}
type GeoIPConfig struct {
	CityDB string `yaml:"city_db"`
	ASN    string `yaml:"asn"`
}
type TrackerConfig struct {
	Enabled         bool     `yaml:"enabled"`
	URLs            []string `yaml:"urls"`
	IntervalMinutes int      `yaml:"interval_minutes"`
	TimeoutSeconds  int      `yaml:"timeout_seconds"`
}
type WebUIConfig struct {
	ListenAddr string `yaml:"listen_addr"`
	ListenPort int    `yaml:"listen_port"`
}

func DefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{Path: "data/torrents.db"},
		DHT:      DHTConfig{BootstrapNodes: []string{"router.utorrent.com:6881", "router.bittorrent.com:6881", "dht.transmissionbt.com:6881", "dht.aelitis.com:6881", "router.silotis.us:6881", "dht.libtorrent.org:25401"}, ListenAddr: "0.0.0.0", ListenPort: 6881, EnableIPv6: true, RateLimit: 100, MaxPeerConns: 100, MetadataWorkers: 4, MetadataTimeoutSeconds: 45},
		Storage:  StorageConfig{Path: "data/torrents", Shards: 5},
		GeoIP:    GeoIPConfig{CityDB: "geoip/GeoLite2-City.mmdb", ASN: "geoip/GeoLite2-ASN.mmdb"},
		Tracker:  TrackerConfig{Enabled: true, URLs: []string{"https://tracker.opentrackr.org:1337/announce", "https://tracker.torrent.eu.org:451/announce"}, IntervalMinutes: 30, TimeoutSeconds: 10},
		WebUI:    WebUIConfig{ListenAddr: "127.0.0.1", ListenPort: 8080},
	}
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.DHT.MetadataWorkers < 1 {
		cfg.DHT.MetadataWorkers = 1
	}
	if cfg.DHT.RateLimit < 1 {
		cfg.DHT.RateLimit = 1
	}
	if cfg.Storage.Shards < 1 {
		cfg.Storage.Shards = 5
	}
	return cfg, nil
}

func SaveDefault(path string) error {
	data, err := yaml.Marshal(DefaultConfig())
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
