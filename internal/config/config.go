package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database DatabaseConfig   `yaml:"database"`
	DHT      DHTConfig        `yaml:"dht"`
	Storage  StorageConfig    `yaml:"storage"`
	GeoIP    GeoIPConfig      `yaml:"geoip"`
	API      APIConfig        `yaml:"api"`
	WebUI    WebUIConfig      `yaml:"webui"`
}

type DatabaseConfig struct {
	Path string `yaml:"path" default:"data/torrents.db"`
}

type DHTConfig struct {
	BootstrapNodes []string        `yaml:"bootstrap_nodes"`
	ListenAddr     string          `yaml:"listen_addr" default:"0.0.0.0"`
	ListenPort     int             `yaml:"listen_port" default:"6881"`
	EnableIPv6     bool            `yaml:"enable_ipv6" default:"true"`
	RateLimit      int             `yaml:"rate_limit" default:"100"` // queries per second
}

type StorageConfig struct {
	Path   string `yaml:"path" default:"data/torrents"`
	Shards int    `yaml:"shards" default:"5"`
}

type GeoIPConfig struct {
	CityDB string `yaml:"city_db" default:"geoip/GeoLite2-City.mmdb"`
	ASN    string `yaml:"asn" default:"geoip/GeoLite2-ASN.mmdb"`
}

type APIConfig struct {
	BaseURL string `yaml:"base_url" default:"http://127.0.0.1:8080/api"`
}

type WebUIConfig struct {
	ListenAddr string `yaml:"listen_addr" default:"127.0.0.1"`
	ListenPort int    `yaml:"listen_port" default:"8080"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Set defaults
	if cfg.Database.Path == "" {
		cfg.Database.Path = "data/torrents.db"
	}
	if cfg.DHT.ListenAddr == "" {
		cfg.DHT.ListenAddr = "0.0.0.0"
	}
	if cfg.DHT.ListenPort == 0 {
		cfg.DHT.ListenPort = 6881
	}
	if cfg.DHT.EnableIPv6 {
		// default true
	}
	if cfg.DHT.RateLimit == 0 {
		cfg.DHT.RateLimit = 100
	}
	if cfg.Storage.Path == "" {
		cfg.Storage.Path = "data/torrents"
	}
	if cfg.Storage.Shards == 0 {
		cfg.Storage.Shards = 5
	}
	if cfg.WebUI.ListenAddr == "" {
		cfg.WebUI.ListenAddr = "127.0.0.1"
	}
	if cfg.WebUI.ListenPort == 0 {
		cfg.WebUI.ListenPort = 8080
	}

	// Default bootstrap nodes
	if len(cfg.DHT.BootstrapNodes) == 0 {
		cfg.DHT.BootstrapNodes = []string{
			"router.utorrent.com:6881",
			"router.bittorrent.com:6881",
			"dht.transmissionbt.com:6881",
			"dht.aelitis.com:6881",
			"router.silotis.us:6881",
			"dht.libtorrent.org:25401",
		}
	}

	return &cfg, nil
}

func DefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{Path: "data/torrents.db"},
		DHT: DHTConfig{
			BootstrapNodes: []string{
				"router.utorrent.com:6881",
				"router.bittorrent.com:6881",
				"dht.transmissionbt.com:6881",
				"dht.aelitis.com:6881",
				"router.silotis.us:6881",
				"dht.libtorrent.org:25401",
			},
			ListenAddr:   "0.0.0.0",
			ListenPort:   6881,
			EnableIPv6:   true,
			RateLimit:    100,
		},
		Storage: StorageConfig{Path: "data/torrents", Shards: 5},
		GeoIP:   GeoIPConfig{CityDB: "geoip/GeoLite2-City.mmdb", ASN: "geoip/GeoLite2-ASN.mmdb"},
		API:     APIConfig{BaseURL: "http://127.0.0.1:8080/api"},
		WebUI:   WebUIConfig{ListenAddr: "127.0.0.1", ListenPort: 8080},
	}
}

func SaveDefault(path string) error {
	cfg := DefaultConfig()
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}