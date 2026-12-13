# Development Log

Use this file first when resuming work. Update it after every implementation or verification milestone.

## Current status — 2026-12-13

**Branch:** `beta`
**Goal:** Complete and verify the bitmagnet-extended DHT indexer, then commit and push source-only changes to GitHub `beta`.

### Implemented

- Real BEP-51 `sample_infohashes` discovery, BEP-5 `get_peers` traversal, bootstrap refresh, IPv4/IPv6 UDP servers, and shared outbound rate limiting.
- Real BEP-9 metadata retrieval through `anacrolix/torrent`; no simulated names, sizes, or fetch successes. Infohash verification and atomic sharded `.torrent` writes are required before indexing metadata.
- Cache-aside API resolution, search/pagination, file lists, `.torrent` downloads, live stats, all-peer and GeoIP-map endpoints.
- MapLibre GL + deck.gl UI, search, file-tree view, downloads, peer list, and live SSE event stream. No Mapbox token is used.
- Local MaxMind City/ASN support (database files remain user-supplied).
- Periodic HTTP/HTTPS open-tracker scraping and persistence.
- Pure-Go SQLite WAL persistence, peer hit-count upserts, legacy migration, and tracker-scrape deduplication.
- Unit tests for storage, API, configuration, database, events, tracker scraping, and UI requirements.

### Verified

- `go test ./...` passed after the initial integration.
- Full binary builds successfully at `/tmp/bitmagnet-extended-test` after replacing the conflicting C SQLite driver with `modernc.org/sqlite`.
- First live DHT run showed real network activity: 28 routing nodes, approximately 20 queries/sec, 154 discovered infohashes in 10 seconds, and IPv6 peers.
- First live run exposed the legacy peers-table foreign key. It rejected DHT-only peers with an empty infohash.
- Added `migrateLegacyPeers` to rebuild only the legacy table without that foreign key.
- `TestMigrateLegacyPeerForeignKey` and `TestPersistenceSearchAndPeerHits` pass; binary rebuild passes.

- Second live run has zero constraint errors and zero panic/fatal messages.
- Second live run captured real metadata success for `9cb7911ef1ac521c515626a9fd590ddb87884da6`; stats showed 71 routing nodes, 553 indexed hashes (including the prior run), 416 peers, and one successful metadata fetch at 30 seconds.
- Confirmed UDP listeners on `0.0.0.0:6881` and `[::]:6881`, TCP listeners on IPv4/IPv6 port 6881, and Web UI only on `127.0.0.1:8080`.
- Confirmed `/api/stats`, `/api/peers`, `/api/healthz`, MapLibre/deck.gl HTML, and continuous SSE stats events.

- Independently loaded the sharded file with `metainfo.LoadFromFile`: SHA-1 infohash matched, name `Toyota Corolla`, size 782492392 bytes, 9 files. API download matched the sharded file byte-for-byte (`cmp` and SHA-256 `edc584b396302140b30ca816c82b45be88f96dcd92ad8f78a5c93e91acf7b6b1`).
- Added `README.md` with build/configuration/API/GeoIP instructions and explicit protocol limitations.
- Final verification passed: `go test ./...`, `go test -race ./...`, and `go vet ./...`.
- `CGO_ENABLED=0 go build -trimpath` passed, producing a statically linked 29 MiB Linux amd64 binary at `/tmp/bitmagnet-extended-static`.
- Added `.gitignore` and removed generated binaries, runtime database/WAL files, and server logs from git tracking. Runtime files remain available locally.
- Test server received SIGTERM and exited cleanly; no test server is left running.

### In progress / next steps

1. [COMPLETED] Verified `go test ./...`, `go test -race ./...`, and `go vet ./...` passed.
2. [COMPLETED] Built static binary with `CGO_ENABLED=0 go build -trimpath` (29 MiB).
3. [COMPLETED] Pushed verified changes to GitHub: commit `bfaa4fb1c9046a7b43fc2db8e01f07bc06813057`.

The source-only changes have been committed and pushed to `origin/beta` on GitHub.

### Important limitations

- MaxMind `.mmdb` files are not bundled. Without them, peers are still recorded but the map has no coordinates.
- The current anacrolix metadata client fetches 40-character BitTorrent v1 infohashes. Do not claim verified BEP-52 v2/hybrid fetching without implementing and testing it.
- HTTP/HTTPS tracker scraping is implemented; UDP trackers are not.
- Public DHT metadata availability varies. Metadata attempts/failures are expected operational counters, not proof of a crash.

### Resume commands

```bash
cd /home/dhtdev/bitmagnet
cat DEVELOPMENT_LOG.md
git status --short --branch
cat /tmp/bitmagnet-live.pid 2>/dev/null || true
tail -80 /tmp/bitmagnet-live.log 2>/dev/null || true
curl -fsS --max-time 5 http://127.0.0.1:8080/api/stats
```
