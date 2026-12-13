# DEVLOG

Single source of truth for resuming work. Read this file, then `ERRORS.md`.

Workflow rules:
- Keep the five sections below current at all times.
- Commit and push at least every 2 hours and after every working milestone.
- Never commit large/binary artefacts: MaxMind/DB-IP `.mmdb`, saved `.torrent`
  archives and Postgres/redis volumes are git-ignored (see `.gitignore`).

---

## Current Status

- **Branch:** `feat/geoip-live-connections` (fork of `bitmagnet-io/bitmagnet` @ `v0.10.1-beta.1`)
- **Build health:** ✅ `go build ./internal/events/... ./internal/geoip/...` clean,
  `go test ./internal/geoip/...` passing, `go vet` clean on both.
- **Overall progress:** backend foundations ~35%. Nothing wired into fx app yet.

## Completed

| # | Milestone | Status |
|---|-----------|--------|
| 1 | Baseline branch + `DEVLOG.md`/`ERRORS.md`/`data/geoip/README.md` + hardened `.gitignore` | ✅ done |
| 2 | `internal/geoip`: offline MMDB loader (City/Country/ASN+ISP), LRU prefix cache, hot-reload watcher, atomic upload, status snapshot, unit tests w/ synthetic MMDB | ✅ done |
| 3 | `internal/events`: `Bus` interface + ring buffers, per-IP stats (1m/1h/24h hits, events, ports, IDs, PTR slot), crawl proof metrics, subscriber fan-out | ✅ done |
| 4 | fx wiring for geoip + events, instrumentation of DHT client/responder/metainfo | ⏳ next |
| 5 | Tracker manager (BEP 15 UDP + BEP 3/48 HTTP) + DB table + CRUD | ⏳ todo |
| 6 | REST + SSE API (`/api/geoip/*`, `/api/events/stream`, `/api/logs/stream`, `/api/torrents*`, `/api/trackers*`, `/api/stats`) | ⏳ todo |
| 7 | Web UI Tab 1 — Connections (dark world map, arcs, ticker, IP Inspector drawer) | ⏳ todo |
| 8 | Web UI Tab 2 — Torrents (search, file inspector, channels, filters) | ⏳ todo |
| 9 | Web UI Tab 3 — Live Log (stream, pause, filters, metrics, export) | ⏳ todo |
| 10 | Web UI Tab 4 — Trackers & GeoIP (tracker CRUD, mmdb uploader) | ⏳ todo |
| 11 | Docker image + compose (`data/geoip` mount) + docs | ⏳ todo |

## Modified Files

### Milestone 1 — baseline
- `DEVLOG.md`, `ERRORS.md`, `data/geoip/README.md`, `data/.gitignore`, `.gitignore`

### Milestone 2 — GeoIP (`internal/geoip/`)
- `geoip.go` (types + Loader interface + loader struct)
- `config.go` (Config + defaults: `./data/geoip`)
- `loader.go` (New, file resolution)
- `loader_reload.go` (Reload, Lookup, Status)
- `loader_upload.go` (Upload, watcher Start/Stop)
- `maxmind.go` (MMDB open + City/ASN/Country record decoding)
- `cache.go` (LRU keyed by /24 & /56 prefix)
- `util.go` (small helpers)
- `geoip_test.go` (4 tests, synthetic MMDB via `mmdbwriter`)
- `geoipfx/module.go` (fx module + lifecycle)

### Milestone 3 — Events (`internal/events/`)
- `types.go` (event name constants + `Connection`)
- `types_stats.go` (`LogEntry`, `IPStats`, `TorrentRef`, `CrawlMetrics`)
- `ring.go` (generic thread-safe ring buffer)
- `bus.go` (Bus interface + bus struct + NewBus)
- `bus_impl.go` (publish/subscribe/ingest/note methods)
- `bus_stats_impl.go` (rates, sweep, prune, compress)
- `stats.go` (per-IP stats store with rolling windows)

### go.mod / go.sum
- `+ github.com/oschwald/maxminddb-golang v1.13.1` (MMDB reader)
- `+ github.com/maxmind/mmdbwriter v1.0.0` (test-only synthetic DB writer)

## Active Bugs

- None known. See `ERRORS.md` for resolved environment issues (no Docker/Postgres/
  GitHub credentials in the dev container).

## Exact Next Step

1. `internal/events/eventsfx/module.go` — provide `NewBus()` as `events.Bus`,
   register `Stop()` on lifecycle; add module to `internal/app/appfx/module.go`
   next to `geoipfx.New()`.
2. Add `events` params to `internal/protocol/dht/client` (outbound queries),
   `internal/protocol/dht/responder` (inbound queries), and
   `internal/protocol/metainfo/metainforequester` (BEP 9 success/failure).
3. Add a `ktable` sampler goroutine in `dhtcrawler` calling
   `bus.NoteKTable(len(GetClosestNodes), SampleHashesAndNodes().TotalHashes)`.

## Environment Notes

- Go 1.27, Node 24 + npm 9. `go mod download` works.
- No Docker CLI / PostgreSQL / GitHub credentials in the dev container:
  validate with `go build ./...`, `go vet ./...`, `go test`, `npm run build`;
  ship Dockerfile + compose and hand the operator the `git push` command.

