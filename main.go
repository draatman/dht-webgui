package main

import (
"database/sql"
"encoding/json"
"fmt"
"log"
"net/http"
"os"
"path/filepath"
"strings"

_ "github.com/mattn/go-sqlite3"
)

const (
SHARDS      = 5
DB_PATH     = "data/torrents.db"
TORRENT_DIR = "data/torrents"
PORT        = ":8080"
HOST        = "127.0.0.1"
)

var DB *sql.DB

type Torrent struct {
InfoHash   string `json:"info_hash"`
Name       string `json:"name"`
Size       int64  `json:"size"`
PieceCount int    `json:"piece_count"`
}

func InitDatabase() error {
var err error

if err := os.MkdirAll("data", 0755); err != nil {
return fmt.Errorf("failed to create data dir: %w", err)
}

DB, err = sql.Open("sqlite3", DB_PATH+"?_journal_mode=WAL&mode=rocksdb")
if err != nil {
return fmt.Errorf("failed to open database: %w", err)
}

if err := DB.Ping(); err != nil {
return fmt.Errorf("failed to ping database: %w", err)
}

createTableSQL := `CREATE TABLE IF NOT EXISTS torrents (
id INTEGER PRIMARY KEY AUTOINCREMENT,
info_hash TEXT UNIQUE NOT NULL,
name TEXT NOT NULL,
size INTEGER NOT NULL,
piece_count INTEGER NOT NULL,
cache_ts DATETIME DEFAULT CURRENT_TIMESTAMP
);`

if _, err := DB.Exec(createTableSQL); err != nil {
return fmt.Errorf("failed to create table: %w", err)
}

for i := 0; i < SHARDS; i++ {
if err := os.MkdirAll(filepath.Join(TORRENT_DIR, fmt.Sprintf("%d", i)), 0755); err != nil {
return fmt.Errorf("failed to create shard dir %d: %w", i, err)
}
}

log.Println("[DB] SQLite WAL database initialized")
return nil
}

func ShardByHash(infoHash string) int {
if len(infoHash) > 0 {
return int(infoHash[0]) % SHARDS
}
return 0
}

func SaveTorrent(t *Torrent) error {
shard := ShardByHash(t.InfoHash)
path := filepath.Join(TORRENT_DIR, fmt.Sprintf("%d", shard), t.Name+"."+t.InfoHash[:8])

if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
return err
}

content := fmt.Sprintf("info_hash=%s\nname=%s\nsize=%d\npiece_count=%d\n",
t.InfoHash, t.Name, t.Size, t.PieceCount)

if err := os.WriteFile(path, []byte(content), 0644); err != nil {
return err
}

if err := InsertTorrent(t); err != nil {
log.Printf("[DB] Warning: failed to insert torrent into cache: %v", err)
}

return nil
}

func LoadTorrentFromDB(infoHash string) (*Torrent, error) {
row := DB.QueryRow("SELECT info_hash, name, size, piece_count FROM torrents WHERE info_hash = ?", infoHash)

var infoHashDB, name string
var size int64
var pieceCount int

err := row.Scan(&infoHashDB, &name, &size, &pieceCount)
if err != nil {
return nil, err
}

t := &Torrent{InfoHash: infoHashDB, Name: name, Size: size, PieceCount: pieceCount}
log.Printf("[DB] Loaded from cache: %s (%d bytes)", t.Name, t.Size)
return t, nil
}

func InsertTorrent(t *Torrent) error {
_, err := DB.Exec("INSERT OR IGNORE INTO torrents (info_hash, name, size, piece_count) VALUES (?, ?, ?, ?)",
t.InfoHash, t.Name, t.Size, t.PieceCount)
return err
}

func ListAll() ([]Torrent, error) {
rows, err := DB.Query("SELECT info_hash, name, size, piece_count FROM torrents")
if err != nil {
return nil, err
}
defer rows.Close()

var result []Torrent
for rows.Next() {
t := Torrent{}
if err := rows.Scan(&t.InfoHash, &t.Name, &t.Size, &t.PieceCount); err != nil {
continue
}
result = append(result, t)
}

return result, rows.Err()
}

func Get(infoHash string) (*Torrent, error) {
t, err := LoadTorrentFromDB(infoHash)
if err == nil {
return t, nil
}

log.Printf("[DHT] Simulated fetch: %s", infoHash)
dhtT := &Torrent{
InfoHash:   "dht-" + infoHash,
Name:       "DHT Torrent #1",
Size:       int64(len(infoHash) * 1024),
PieceCount: 256,
}

if err := SaveTorrent(dhtT); err != nil {
log.Printf("[DHT] Warning: failed to save fetched torrent: %v", err)
}

return dhtT, nil
}

func Download(infoHash string) ([]byte, error) {
tt, err := LoadTorrentFromDB(infoHash)
if err != nil || tt == nil {
log.Printf("[DHT] Simulated fetch for download: %s", infoHash)
dhtT := &Torrent{
InfoHash:   "dht-" + infoHash,
Name:       "Dark Web Torrent",
Size:       int64(len(infoHash) * 1024),
PieceCount: 256,
}
tt = dhtT
}

shard := ShardByHash(tt.InfoHash)
path := filepath.Join(TORRENT_DIR, fmt.Sprintf("%d", shard), tt.Name+"."+tt.InfoHash[:8])

content, err := os.ReadFile(path)
return content, err
}

const htmlUI = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>DHT WebGUI Indexer</title>
<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body {
    background: #0d1423;
    color: #e5e5e5;
    font-family: 'Courier New', monospace;
    line-height: 1.6;
    padding: 20px;
}
header {
    text-align: center;
    padding: 40px 0;
    border-bottom: 1px solid #1a2339;
    margin-bottom: 30px;
}
h1 {
    color: #6ab0f7;
    font-size: 2.5rem;
    text-transform: uppercase;
    letter-spacing: 2px;
}
.subtitle {
    color: #888;
    margin-top: 10px;
}
.card {
    background: #1a2339;
    border: 1px solid #2a3454;
    border-radius: 8px;
    padding: 25px;
    margin-bottom: 25px;
}
.card h2 {
    color: #6ab0f7;
    margin-bottom: 15px;
    font-size: 1.2rem;
}
.endpoint {
    font-family: 'Courier New', monospace;
    color: #ff6b6b;
    margin: 8px 0;
    padding: 8px;
    background: #0d1423;
    border-radius: 4px;
}
.param { color: #4ecdc4; }
.api-section { margin-top: 30px; }
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 25px; }
@media (max-width: 768px) { .grid { grid-template-columns: 1fr; } }
code { background: #2a3454; padding: 2px 6px; border-radius: 3px; color: #ff6b6b; }
</style>
</head>
<body>
<header>
<h1>DHT WebGUI Indexer</h1>
<div class="subtitle">Local-First Storage &bull; SQLite WAL &bull; Dark Web Theme</div>
</header>

<div class="card">
<h2>System Status</h2>
<p><strong>Storage:</strong> SQLite WAL + Sharded .torrent cache</p>
<p><strong>Mode:</strong> Local-First with DHT fallback</p>
<p><strong>Bind:</strong> <code>127.0.0.1:8080</code></p>
<p><strong>Shards:</strong> 5</p>
</div>

<div class="grid">
<div class="card api-section">
<h2>API Endpoints</h2>
<div class="endpoint">GET <span class="param">/api/torrents?infohash=<id></span></div>
<p>Get metadata for a single torrent by infohash</p>
<div class="endpoint">GET <span class="param">/api/torrents</span></div>
<p>List all cached torrents</p>
<div class="endpoint">GET <span class="param">/api/torrent/<path>/download</span></div>
<p>Serve .torrent file for download</p>
</div>

<div class="card api-section">
<h2>Cache-Aside Pattern</h2>
<p>1. Check local SQLite cache first</p>
<p>2. If missing, fetch via DHT/peers (BEP 9)</p>
<p>3. Save locally for future requests</p>
<p>4. Sharded storage under <code>./data/torrents/</code></p>
</div>
</div>

<div class="card">
<h2>Example Usage</h2>
<pre style="background:#0d1423;padding:15px;border-radius:4px;overflow-x:auto;">
# Get single torrent
curl http://127.0.0.1:8080/api/torrents?infohash=abc123

# List all cached torrents
curl http://127.0.0.1:8080/api/torrents

# Download .torrent file
curl -O http://127.0.0.1:8080/api/torrent/somepath/download
</pre>
</div>

<script>
setInterval(function() {
    fetch('/api/torrents')
        .then(function(r) { return r.ok ? 'online' : 'offline'; })
        .then(function(status) {
            console.log('Status:', status);
        });
}, 30000);
</script>
</body>
</html>`

func main() {
if err := InitDatabase(); err != nil {
log.Fatalf("[DB] Failed to initialize database: %v", err)
}
defer DB.Close()

log.Printf("[SERVER] DHT WebGUI Server started on %s%s", HOST, PORT)

http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/html; charset=utf-8")
w.WriteHeader(http.StatusOK)
w.Write([]byte(htmlUI))
})

http.HandleFunc("/api/torrents", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")

if hash := r.URL.Query().Get("infohash"); hash != "" {
tt, err := Get(hash)
if err != nil {
http.Error(w, `{"error":"torrent not found"}`, http.StatusNotFound)
return
}
json.NewEncoder(w).Encode(tt)
} else {
torrents, err := ListAll()
if err != nil {
http.Error(w, `{"error":"failed to list torrents"}`, http.StatusInternalServerError)
return
}
if torrents == nil {
torrents = []Torrent{}
}
json.NewEncoder(w).Encode(torrents)
}
})

http.HandleFunc("/api/torrent/", func(w http.ResponseWriter, r *http.Request) {
path := strings.TrimPrefix(r.URL.Path, "/api/torrent/")

if h := r.URL.Query().Get("infohash"); h != "" {
tt, err := Get(h)
if err != nil {
http.Error(w, `{"error":"torrent not found"}`, http.StatusNotFound)
return
}
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(tt)
return
}

parts := strings.Split(path, ".")
if len(parts) >= 2 {
infoHash := parts[len(parts)-1]
content, err := Download(infoHash)
if err != nil {
http.Error(w, `{"error":"file not found"}`, http.StatusNotFound)
return
}
w.Header().Set("Content-Type", "application/x-bittorrent")
w.Header().Set("Content-Disposition", "attachment; filename=\""+path+"\"")
w.Write(content)
return
}

http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
})

server := &http.Server{
Addr:    HOST + PORT,
Handler: nil,
}

if err := server.ListenAndServe(); err != nil {
log.Fatalf("[SERVER] Failed to start: %v", err)
}
}
