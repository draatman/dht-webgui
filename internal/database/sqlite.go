package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"go.uber.org/zap"
)

type DB struct {
	*sql.DB
	logger *zap.SugaredLogger
}

type Torrent struct {
	InfoHash   string    `json:"info_hash"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	PieceCount int       `json:"piece_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Peer struct {
	IP       string    `json:"ip"`
	Port     int       `json:"port"`
	InfoHash string    `json:"info_hash"`
	Country  string    `json:"country,omitempty"`
	ISP      string    `json:"isp,omitempty"`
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
	RoutingNodes     int     `json:"routing_nodes"`
}

func New(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on", dbPath)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	return &DB{DB: db, logger: zap.NewNop().Sugar()}, nil
}

func (db *DB) SetLogger(logger *zap.SugaredLogger) {
	db.logger = logger
}

func (db *DB) Migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS torrents (
    info_hash TEXT PRIMARY KEY,
    name TEXT NOT NULL DEFAULT '',
    size INTEGER NOT NULL DEFAULT 0,
    piece_count INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS peers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ip TEXT NOT NULL,
    port INTEGER NOT NULL,
    info_hash TEXT NOT NULL,
    country TEXT DEFAULT '',
    isp TEXT DEFAULT '',
    lat REAL DEFAULT 0,
    lon REAL DEFAULT 0,
    last_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    hit_count INTEGER NOT NULL DEFAULT 1,
    FOREIGN KEY (info_hash) REFERENCES torrents(info_hash) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_peers_info_hash ON peers(info_hash);
CREATE INDEX IF NOT EXISTS idx_peers_ip ON peers(ip);
CREATE INDEX IF NOT EXISTS idx_peers_last_seen ON peers(last_seen);
CREATE INDEX IF NOT EXISTS idx_torrents_created_at ON torrents(created_at);

CREATE TABLE IF NOT EXISTS dht_stats (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    routing_nodes INTEGER NOT NULL DEFAULT 0,
    queries_per_sec REAL NOT NULL DEFAULT 0,
    infohashes_per_min REAL NOT NULL DEFAULT 0,
    metadata_fetches INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tracker_scrapes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tracker_url TEXT NOT NULL,
    info_hash TEXT NOT NULL,
    seeders INTEGER NOT NULL DEFAULT 0,
    leechers INTEGER NOT NULL DEFAULT 0,
    completed INTEGER NOT NULL DEFAULT 0,
    scraped_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to migrate: %w", err)
	}
	db.logger.Info("database migrations complete")
	return nil
}

func (db *DB) InsertTorrent(t *Torrent) error {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO torrents (info_hash, name, size, piece_count)
		VALUES (?, ?, ?, ?)
	`, t.InfoHash, t.Name, t.Size, t.PieceCount)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		UPDATE torrents SET name = ?, size = ?, piece_count = ?, updated_at = CURRENT_TIMESTAMP
		WHERE info_hash = ?
	`, t.Name, t.Size, t.PieceCount, t.InfoHash)
	return err
}

func (db *DB) GetTorrent(infoHash string) (*Torrent, error) {
	t := &Torrent{}
	err := db.QueryRow(`
		SELECT info_hash, name, size, piece_count, created_at, updated_at
		FROM torrents WHERE info_hash = ?
	`, infoHash).Scan(&t.InfoHash, &t.Name, &t.Size, &t.PieceCount, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return t, nil
}

func (db *DB) ListTorrents(limit int) ([]Torrent, error) {
	rows, err := db.Query(`
		SELECT info_hash, name, size, piece_count, created_at, updated_at
		FROM torrents ORDER BY updated_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var torrents []Torrent
	for rows.Next() {
		var t Torrent
		if err := rows.Scan(&t.InfoHash, &t.Name, &t.Size, &t.PieceCount, &t.CreatedAt, &t.UpdatedAt); err != nil {
			continue
		}
		torrents = append(torrents, t)
	}
	return torrents, rows.Err()
}

func (db *DB) InsertPeer(ip string, port int, infoHash string, country, isp string, lat, lon float64) error {
	_, err := db.Exec(`
		INSERT INTO peers (ip, port, info_hash, country, isp, lat, lon, last_seen, hit_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, 1)
		ON CONFLICT(ip, port, info_hash) DO UPDATE SET
			last_seen = CURRENT_TIMESTAMP,
			hit_count = hit_count + 1,
			country = COALESCE(?, country),
			isp = COALESCE(?, isp),
			lat = COALESCE(?, lat),
			lon = COALESCE(?, lon)
	`, ip, port, infoHash, country, isp, lat, lon, country, isp, lat, lon)
	return err
}

func (db *DB) GetPeersForMap(limit int) ([]Peer, error) {
	rows, err := db.Query(`
		SELECT ip, port, info_hash, country, isp, lat, lon, last_seen, hit_count
		FROM peers
		WHERE lat != 0 OR lon != 0
		ORDER BY hit_count DESC, last_seen DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var peers []Peer
	for rows.Next() {
		var p Peer
		if err := rows.Scan(&p.IP, &p.Port, &p.InfoHash, &p.Country, &p.ISP, &p.Lat, &p.Lon, &p.LastSeen, &p.HitCount); err != nil {
			continue
		}
		peers = append(peers, p)
	}
	return peers, rows.Err()
}

func (db *DB) GetStats() (*Stats, error) {
	s := &Stats{}
	db.QueryRow("SELECT COUNT(*) FROM torrents").Scan(&s.TorrentsCount)
	db.QueryRow("SELECT COUNT(*) FROM peers").Scan(&s.PeersCount)
	db.QueryRow("SELECT routing_nodes FROM dht_stats ORDER BY timestamp DESC LIMIT 1").Scan(&s.RoutingNodes)
	db.QueryRow("SELECT queries_per_sec FROM dht_stats ORDER BY timestamp DESC LIMIT 1").Scan(&s.QueriesPerSec)
	db.QueryRow("SELECT infohashes_per_min FROM dht_stats ORDER BY timestamp DESC LIMIT 1").Scan(&s.InfoHashesPerMin)
	db.QueryRow("SELECT metadata_fetches FROM dht_stats ORDER BY timestamp DESC LIMIT 1").Scan(&s.MetadataFetches)
	return s, nil
}

func (db *DB) RecordStats(routingNodes int, queriesPerSec, infohashesPerMin float64, metadataFetches int64) error {
	_, err := db.Exec(`
		INSERT INTO dht_stats (routing_nodes, queries_per_sec, infohashes_per_min, metadata_fetches)
		VALUES (?, ?, ?, ?)
	`, routingNodes, queriesPerSec, infohashesPerMin, metadataFetches)
	return err
}

func (db *DB) RecordTrackerScrape(trackerURL, infoHash string, seeders, leechers, completed int) error {
	_, err := db.Exec(`
		INSERT INTO tracker_scrapes (tracker_url, info_hash, seeders, leechers, completed, scraped_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, trackerURL, infoHash, seeders, leechers, completed)
	return err
}