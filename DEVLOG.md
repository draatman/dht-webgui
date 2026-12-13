# DEVLOG — bitmagnet-extended

## Status
**Branch:** `beta`  •  **Last updated:** 2026-12-13 (session 2)
**Build:** ✅ compiles (`go build -o /tmp/bmtest .` returns clean)
**Purpose:** Go single-binary DHT/metadata indexer + dark Web UI. Based on the bitmagnet blueprint using `anacrolix/dht/v2` + `anacrolix/torrent` + SQLite WAL (pure-Go `modernc.org/sqlite`).

## What works (verified live earlier)
- Real BEP-51 `sample_infohashes` discovery + BEP-5 `get_peers` traversal, IPv4+IPv6 UDP on 6881, TCP BitTorrent listener on 6881, Web UI on 127.0.0.1:8080.
- Real BEP-9 metadata fetch; SHA-1 verified before saving sharded `.torrent` files under `data/torrents/{0-4}/`.
- SQLite WAL database, peer hit-count upserts, legacy peer FK migration.
- Confirmed real metadata fetch + API download byte-identical to sharded file (Toyota Corolla infohash `9cb7911e…84da6`).

## Modified Files (this session)
- `internal/api/torrents.go` — Added DHT-neighbor, peer-source, downloads, and metadata-status endpoints; removed broken `ListLocalNodes`/`GetRecentMetadataJob` calls that broke the build.
- `internal/api/handler.go` — Registered `/dht/neighbors`, `/peers/sources`, `/downloads`, `/dht/metadata/:hash/status`.
- `internal/database/peers.go` — Added `ListDHTNodes(limit)` and `CountBySource()`.
- `internal/storage/storage.go` — Added `DownloadInfo` type and `GetDownloads()`.
- `internal/dht/metadata.go` — (Earlier) removed premature `defer t.Drop()` that caused `panic: already closed` on shutdown. See ERRORS.md.

## Next Step (TODO for next agent)
1. Rebuild the Web UI as a **4-tab dark app** (currently a single-page layout):
   - Tab 1 `Connections`: MapLibre world map streaming DHT/tracker peer IPs via SSE/WebSocket, pulsing markers + arcs to server, color-coded event types; docked live connection ticker (time, IP, flag, city, ISP/ASN, protocol, port, torrent name/hash); click → IP Inspector drawer (reverse DNS, geo, ASN, hit rates 1m/1h/24h, first/last seen, associated torrents).
   - Tab 2 `Torrents`: real-time searchable table (name, infohash, size, files, created, seed/leech, source, magnet), expandable File Inspector (tree, sizes, extensions, piece info, trackers+scrape), include/exclude filters, saved "Channels".
   - Tab 3 `Live Log`: full-screen SSE stream with pause/resume, filters (level/protocol/IP/infohash), crawl metrics (routing size, packets/sec, infohashes/min, metadata rate), export.
   - Tab 4 `Trackers & GeoIP`: add/edit UDP(BEP15)+HTTP(BEP3/48) trackers; `.mmdb` drop-in/upload manager with **hot-reload** + status panel.
2. Add GeoIP uploader endpoint (`POST /api/geoip/upload`) + hot-reload of `geoip.Lookup`.
3. Load `.mmdb` from `./data/geoip/` (currently `./geoip/`).

## Running
```bash
cd /home/dhtdev/bitmagnet
go build -o bitmagnet . && ./bitmagnet -config config.yaml
# UI: http://127.0.0.1:8080
```
