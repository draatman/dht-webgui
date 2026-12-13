# DEVLOG

Single source of truth for resuming work. Read this file, then `ERRORS.md`.

Workflow rules:
- Keep the five sections below current at all times.
- Commit and push at least every 2 hours and after every working milestone.
- Never commit large/binary artefacts: MaxMind/DB-IP `.mmdb`, saved `.torrent`
  archives and Postgres/redis volumes are git-ignored (see `.gitignore`).

---

## Current Status

- **Live activity (local changes):** DHT and other connection events now
  produce activity log entries. Both feeds batch updates every 500 ms, use
  bounded virtual lists, and pause when scrolling into older entries; Resume
  returns to the newest entries. Map animations are capped and avoid replaying
  the same events. The activity log is not a capture of all application logs.
- **Live activity verification:** the event bus race test, Angular lint and
  production build, and a browser check with synthetic high-rate streams cover
  the local changes. The mock server does not test real DHT or GraphQL.
- **npm lockfile:** regenerated with the Node 20/npm 10 toolchain, adding the
  missing nested Angular 17 peer. A clean `npm ci` and the production Docker
  image build both passed. The fix is local to `feat/geolite2-updates`.
- **Container ZIP tool:** added Alpine `7zip` to the runtime image definition.
  An isolated container extracted the supplied LZMA Country ZIP and set mode
  `0644`; no running service or persistent data was changed. Automatic
  startup extraction is not implemented, and a local test file still needs
  correction.
- **Upload permissions:** validated GeoIP uploads are installed as `0644` in
  the configured shared GeoIP directory, matching the updater's file access.
  Direct LZMA ZIP extraction remains blocked; see `ERRORS.md`.
- **Country and archives:** the existing GeoIP screen accepts City, ASN and
  Country MMDBs or matching stored/deflate GeoLite ZIPs; the updater requests all three.
  The remote ZIPs use LZMA and require local extraction before upload because
  adding an LZMA dependency was denied.
  The remote `feat/geoip-live-connections` branch has three ZIPs, not included
  here. See `ERRORS.md` for the redistribution and history concern.
- **Deployment follow-up:** this branch binds the unauthenticated UI to
  loopback, preserves BitTorrent port mappings, excludes `.env` files from the
  Docker context, and documents SSH tunnelling and the reported missing-network
  container recovery. The network attachment's underlying cause is unknown.
- **Incomplete:** automatic startup extraction and the local test syntax error
  remain unresolved. The successful image build does not verify deployment.
- **MaxMind updater:** optional Compose overlay runs MaxMind's official
  `geoipupdate` against the existing watched GeoIP directory. See the install
  guide for credentials, update monitoring, attribution, and license obligations.
  Updater image v8.0.0 runs; authenticated downloads were not tested.
- **GeoIP:** invalid manual uploads are tested not to replace the current MMDB;
  loader reloads keep mapped files open while concurrent lookups use them.
- **Checks:** `go test ./...`, `go test -race ./internal/geoip/...`, Angular
  production build and lint passed. Docker Compose is unavailable; its YAML
  and required port/updater values were checked without running services.
- **PC install guide:** `docs/INSTALL.md` now has Windows, macOS and Linux
  Docker setup, startup, verification, persistence and troubleshooting steps,
  including the npm peer-dependency failure in older Dockerfile checkouts.
- **Session 2026-12-13:** focused web type-safety fixes landed; full Go tests pass,
  Angular lint passes, Angular unit tests pass 27/27, and the embedded Angular
  production build passes.
- **Angular final rerun:** the earlier 27/27 pass is verified. A subsequent non-root
  rerun invocation was denied by session authorization and was not retried.
- **npm:** removed the unused Puppeteer dev dependency. Plain
  `npm ci --no-audit --no-fund` now succeeds, and the lockfile contains no
  Puppeteer browser-download dependencies.
- **Docker:** Docker Engine is ready. Docker Compose v2/plugin is missing from this
  host and external binary/system-package installation is blocked; native Docker
  Engine verification passed:
  - Image: `bitmagnet-inspector:latest`
  - PostgreSQL container: `bitmagnet-postgres` accepting connections on port 5432
  - App container: `bitmagnet-inspector` healthy
  - Migrations: successfully applied to version 21
  - Web UI: `http://127.0.0.1:3333/webui` returned 51,890 bytes
  - Stats API: `http://127.0.0.1:3333/api/stats` returned JSON
- **GitHub:** HTTPS origin and `gh auth status` are valid for `draatman/dht-webgui`.
- **Final commit:** `648617f` on `feat/geoip-live-connections`.
- **Push status:** Blocked for this session by destination-branch write authorization.
  `gh auth status` is valid and `origin` points to `draatman/dht-webgui`; no further
  push retry was attempted after the authorization denial.

- **Branch:** `feat/geoip-live-connections` (fork of `bitmagnet-io/bitmagnet` @ `v0.10.1-beta.1`)
- **Build health:** ✅ `go build ./...` clean; `go test ./internal/geoip ./internal/tracker` passing;
  Angular production build clean (1.78 MB); full Go binary embeds UI + map asset (65 MB).
- **LIVE END-TO-END VERIFIED** against a real local PostgreSQL 16.2 (see below).
- **Overall progress:** backend + Web UI + Docker done; deployment/verification complete.

### Live verification (session 3)
Ran `worker run --keys=http_server --keys=dht_crawler` against local Postgres:
- DHT crawler **live**: 435 routing nodes, ~21 UDP qps, ~588 infohashes/min, real BEP 9
  metadata fetches (47 successes / 526 attempts).
- Real torrents discovered and persisted with names/sizes/file counts.
- 6 default trackers seeded (5 UDP + 1 HTTP); `POST /api/trackers/scrape/:hash` hit all
  UDP trackers live (BEP 15 protocol confirmed working — 0 seeders for the rare test torrent).
- GeoIP upload + hot-reload verified: uploaded synthetic `GeoLite2-City.mmdb` +
  `GeoLite2-ASN.mmdb` via `POST /api/geoip/upload` → `cityReady:true asnReady:true`
  (149 networks each), no restart.
- `/api/stats`, `/api/connections`, `/api/torrents`, `/api/trackers` all returned live data.
- Web UI served at `/webui`; embedded map asset `assets/map/world-110m.json` (107 KB) served.

## Completed

| # | Milestone | Status |
|---|-----------|--------|
| 1 | Baseline branch + docs + `.gitignore` (mmdb/torrent/volumes) | ✅ done |
| 2 | `internal/geoip`: offline MMDB loader (City/Country/ASN+ISP), LRU cache, hot-reload watcher, atomic upload, unit tests | ✅ done |
| 3 | `internal/events`: Bus + ring buffers, per-IP 1m/1h/24h stats, crawl metrics, SSE fan-out | ✅ done |
| 4 | Instrument DHT responder/client, BEP 9 requester, crawler k-table metrics | ✅ done |
| 5 | `internal/tracker`: BEP 15 UDP + BEP 3/48 HTTP scrape/announce, trackers migration, CRUD, periodic loop | ✅ done |
| 6 | `internal/api`: REST + SSE (connections, logs, stats, IP inspector, geoip status/reload/upload, torrent search/detail/files, trackers CRUD/scrape/peers) | ✅ done |
| 7 | Web UI Tab `Map & Connections`: SVG world map (offline TopoJSON), pulsing pins, animated arcs, event colours, split/resizable ticker, Honeypot IP Inspector drawer | ✅ done |
| 8 | Web UI Tab `Search & Filters`: search table, regex/include/exclude, size/file/source filters, file-tree drawer, saved Channels | ✅ done |
| 9 | Web UI Tab `Live Log`: stream, pause/resume, filters, metrics, NDJSON export | ✅ done |
| 10 | Web UI Tab `Trackers & GeoIP`: tracker CRUD + bulk import + `.mmdb` uploader/status | ✅ done |
| 11 | Dockerfile (Node→Go→Alpine multi-stage) + `docker-compose.prod.yml` (`data/geoip` mount) | ✅ done |
| 12 | Live end-to-end verification on real PostgreSQL | ✅ done |

## Modified Files

### New Go packages
- `internal/geoip/*` (geoip.go, config.go, loader*.go, maxmind.go, cache.go, util.go, geoip_test.go, geoipfx/module.go)
- `internal/events/*` (types.go, types_stats.go, ring.go, bus.go, bus_impl.go, bus_stats_impl.go, stats.go, eventsfx/module.go)
- `internal/tracker/*` (protocol.go, udp.go, udp_ops.go, http.go, manager.go, config.go, manager_impl.go, manager_crud.go, manager_stats.go, manager_scrape.go, manager_loop.go, helpers.go, util.go, tracker_test.go, trackerfx/module.go)
- `internal/api/*` (factory.go, routes.go, stream.go, helpers.go, geoip.go, dns.go, trackers.go, torrents.go, torrent_filters.go)
- `internal/dhtcrawler/metrics_sample.go`
- `migrations/00021_trackers.sql`
- `tools/genmmdb/main.go` (dev helper to synthesise test `.mmdb` files)

### Modified Go files
- `internal/app/appfx/module.go` (register events, geoip, tracker, api)
- `internal/protocol/dht/responder/{node_discovery.go,factory.go}` (inbound events)
- `internal/protocol/dht/client/{logger.go,factory.go}` (outbound events)
- `internal/protocol/metainfo/metainforequester/{logger.go,factory.go}` (BEP 9 events)
- `internal/dhtcrawler/{crawler.go,factory.go,persist.go}` (events bus, k-table metrics, torrent notes)

### Web UI
- `webui/src/app/inspector/*` (models, api service, connections, torrents, live-log, trackers-geoip, ip-inspector, map/*)
- `webui/src/assets/map/world-110m.json` (world-atlas TopoJSON, ships offline)
- `webui/src/app/app.routes.ts` (new tabs), `webui/src/app/layout/layout.component.html` (top nav)
- `webui/angular.json` (emit `src/assets`)

### Infra / docs
- `Dockerfile` (multi-stage incl. Angular build), `docker-compose.prod.yml`
- `DEVLOG.md`, `ERRORS.md`, `data/geoip/README.md`, `.gitignore`

## Active Bugs

- None. See `ERRORS.md` for resolved environment issues.

## Exact Next Step

1. (Done) Branch pushed to `draatman/dht-webgui` — open the PR:
   <https://github.com/draatman/dht-webgui/pull/new/feat/geoip-live-connections>
2. Optional polish: heat-map aggregation in `WorldMapComponent` (dot mode is primary),
   a country-choropleth toggle, and a UI toggle for the tracker scrape scheduler.
3. Optional: pre-download a real `GeoLite2-City.mmdb` + `GeoLite2-ASN.mmdb` into
   `data/geoip/` for full geo coverage (git-ignored).

## Environment Notes

- Go 1.27, Node 24, npm 11. `go mod download` works.
- **No Docker CLI** in this container — Dockerfile/images shipped for the operator to build.
- **PostgreSQL was installed for live testing** via the Zonky embedded binaries:
  `https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-linux-amd64/16.2.0/*.jar`
  → extracted `postgres-linux-x86_64.txz` → `initdb`/`pg_ctl` under `/tmp/pg/root/bin` (see ERRORS.md).
- `node_modules` had to be reinstalled (`npm install`) because a prior partial install left it
  incomplete; `mmdbwriter` is test-only in go.mod.

## Git remotes / push status

- `origin` → `https://github.com/draatman/dht-webgui.git` (**your repo** — push target).
- `upstream` → `https://github.com/bitmagnet-io/bitmagnet.git` (read-only base we forked).
- Branch `feat/geoip-live-connections` is **pushed** and tracking `origin/feat/geoip-live-connections`
  (HEAD `89568db`). PR link: <https://github.com/draatman/dht-webgui/pull/new/feat/geoip-live-connections>
- Existing branches on `origin` (`master`, `beta`, `beta1`, `bitmagnet-extended`) were **not**
  touched. This Go + Angular + Postgres implementation lives on the new branch only.

Notes: the earlier "403 Permission denied" was because `origin` still pointed at the upstream
`bitmagnet-io/bitmagnet` org repo (you can't push there). Renaming it to `upstream` and pointing
`origin` at `draatman/dht-webgui` fixed it — the push then succeeded.



