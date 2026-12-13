package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct{ *sql.DB }

type File struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type Torrent struct {
	InfoHash        string     `json:"info_hash"`
	Name            string     `json:"name"`
	Size            int64      `json:"size"`
	PieceCount      int        `json:"piece_count"`
	Files           []File     `json:"files"`
	FilesJSON       string     `json:"-"`
	StoragePath     string     `json:"-"`
	MetadataFetched bool       `json:"metadata_fetched"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	MetadataAt      *time.Time `json:"metadata_at,omitempty"`
}

type Peer struct {
	IP       string    `json:"ip"`
	Port     int       `json:"port"`
	InfoHash string    `json:"info_hash,omitempty"`
	Country  string    `json:"country,omitempty"`
	ASN      string    `json:"asn,omitempty"`
	ISP      string    `json:"isp,omitempty"`
	Client   string    `json:"client,omitempty"`
	Source   string    `json:"source"`
	Lat      float64   `json:"lat,omitempty"`
	Lon      float64   `json:"lon,omitempty"`
	LastSeen time.Time `json:"last_seen"`
	HitCount int       `json:"hit_count"`
}

type Stats struct {
	TorrentsCount    int64   `json:"torrents_count"`
	PeersCount       int64   `json:"peers_count"`
	QueriesPerSec    float64 `json:"queries_per_sec"`
	InfoHashesPerMin float64 `json:"infohashes_per_min"`
	MetadataFetches  int64   `json:"metadata_fetches"`
	MetadataAttempts int64   `json:"metadata_attempts"`
	MetadataFailures int64   `json:"metadata_failures"`
	RoutingNodes     int     `json:"routing_nodes"`
	TotalInfoHashes  int64   `json:"total_infohashes"`
	UptimeSeconds    int64   `json:"uptime_seconds"`
	UpdatedAt        string  `json:"updated_at,omitempty"`
}

func New(dbPath string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("connect database: %w", err)
	}
	if _, err := sqlDB.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000; PRAGMA foreign_keys=ON; PRAGMA synchronous=NORMAL;`); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("configure SQLite WAL: %w", err)
	}
	return &DB{DB: sqlDB}, nil
}

func (db *DB) Migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS torrents (
 info_hash TEXT PRIMARY KEY, name TEXT NOT NULL DEFAULT '', size INTEGER NOT NULL DEFAULT 0,
 piece_count INTEGER NOT NULL DEFAULT 0, files_json TEXT NOT NULL DEFAULT '[]',
 storage_path TEXT NOT NULL DEFAULT '', metadata_at DATETIME,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS peers (
 id INTEGER PRIMARY KEY AUTOINCREMENT, ip TEXT NOT NULL, port INTEGER NOT NULL DEFAULT 0,
 info_hash TEXT NOT NULL DEFAULT '', country TEXT NOT NULL DEFAULT '', asn TEXT NOT NULL DEFAULT '',
 isp TEXT NOT NULL DEFAULT '', client TEXT NOT NULL DEFAULT '', source TEXT NOT NULL DEFAULT 'dht',
 lat REAL NOT NULL DEFAULT 0, lon REAL NOT NULL DEFAULT 0,
 last_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, hit_count INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS dht_stats (
 id INTEGER PRIMARY KEY AUTOINCREMENT, timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 routing_nodes INTEGER NOT NULL DEFAULT 0, queries_per_sec REAL NOT NULL DEFAULT 0,
 infohashes_per_min REAL NOT NULL DEFAULT 0, metadata_fetches INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS tracker_scrapes (
 id INTEGER PRIMARY KEY AUTOINCREMENT, tracker_url TEXT NOT NULL, info_hash TEXT NOT NULL,
 seeders INTEGER NOT NULL DEFAULT 0, leechers INTEGER NOT NULL DEFAULT 0,
 completed INTEGER NOT NULL DEFAULT 0, scraped_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 UNIQUE(tracker_url, info_hash)
);`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	for table, columns := range map[string]map[string]string{
		"torrents": {"files_json": "TEXT NOT NULL DEFAULT '[]'", "storage_path": "TEXT NOT NULL DEFAULT ''", "metadata_at": "DATETIME"},
		"peers":    {"asn": "TEXT NOT NULL DEFAULT ''", "client": "TEXT NOT NULL DEFAULT ''", "source": "TEXT NOT NULL DEFAULT 'dht'"},
	} {
		for name, definition := range columns {
			if err := db.ensureColumn(table, name, definition); err != nil {
				return err
			}
		}
	}
	if err := db.migrateLegacyPeers(); err != nil {
		return err
	}
	statements := []string{
		`UPDATE torrents SET name='',size=0,piece_count=0 WHERE metadata_at IS NULL AND (name='announced' OR name LIKE 'dht-torrent-%')`,
		`DELETE FROM peers WHERE id NOT IN (SELECT MAX(id) FROM peers GROUP BY ip, port, info_hash, source)`,
		`DELETE FROM tracker_scrapes WHERE id NOT IN (SELECT MAX(id) FROM tracker_scrapes GROUP BY tracker_url, info_hash)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_peers_identity ON peers(ip, port, info_hash, source)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_tracker_identity ON tracker_scrapes(tracker_url, info_hash)`,
		`CREATE INDEX IF NOT EXISTS idx_peers_last_seen ON peers(last_seen)`,
		`CREATE INDEX IF NOT EXISTS idx_torrents_updated ON torrents(updated_at)`,
		`CREATE INDEX IF NOT EXISTS idx_tracker_hash ON tracker_scrapes(info_hash, scraped_at)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("migrate indexes: %w", err)
		}
	}
	return nil
}

func (db *DB) ensureColumn(table, name, definition string) error {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, primaryKey int
		var columnName, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &columnName, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		if strings.EqualFold(columnName, name) {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, name, definition))
	return err
}
