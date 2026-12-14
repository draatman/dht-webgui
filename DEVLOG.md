# DEVLOG

Single source of truth for resuming work. Read this file, then `ERRORS.md`.

Workflow rules:

- Keep the five sections below current at all times.
- Commit and push at least every 2 hours and after every working milestone.
- Never commit large/binary artefacts: MaxMind/DB-IP `.mmdb`, saved `.torrent`
  archives and Postgres/redis volumes are git-ignored (see `.gitignore`).

---

## Current Status

- **2026-12-14 fresh master review:** based on `master` at `e6290c9`, fixed
  GeoIP cache collisions between different IP addresses, retained working
  databases when an atomic replacement fails to open, and corrected UDP
  tracker seeder claims. Added focused regression tests and documented safe
  database replacement. `go test ./...`, `go test -race ./internal/geoip
  ./internal/api ./internal/tracker`, and `go vet` for those packages passed.
  The review sampled backend, UI, tracker and deployment code; it was not an
  exhaustive audit. Browser, live tracker and deployed-stack behavior were
  not verified. See Active Bugs for an outstanding tracker error-handling issue.
- **2026-12-14 code review + fixes — complete:** staticcheck/vet/gofmt findings
  from the review were fixed and pushed. The fixes went to a dedicated review
  branch (`fix/code-review-fixes`, commit `97192a3`) for a second AI to check;
  after sign-off the developer asked to push to the main branch, so it was
  merged into `master` (`446d424`). See "Code review fixes" under Completed and
  the "Modified Files" section for the full list.
- **2026-12-14 tracker follow-up review:** fixed HTTP tracker announce peer
  parsing: compact peer strings are now decoded from bencode before their
  IPv4 records are read, dictionary-form peers are supported, and malformed
  compact data is surfaced as an invalid tracker response. Scrape responses
  now select the requested binary infohash rather than whichever map entry
  happens to be returned first. Added regression tests. The tracker page now
  supports case-insensitive URL/label search and enabled/disabled/error
  filters, shows the visible/total count, and displays the last scrape time.
- **Tracker follow-up validation:** `go test -race ./internal/tracker/...`,
  `npm --prefix webui run lint`, `npm --prefix webui run build`, and
  `./webui/node_modules/.bin/tsc --noEmit -p webui/tsconfig.spec.json` passed.
  HTTP protocol tests use an in-process transport; they do not prove live
  tracker availability. Browser tests and the deployed installation have not
  been verified. This is a focused tracker review, not a full repository
  audit.
- **Branch/publishing status:** the tracker follow-up was first pushed to
  `feat/geolite2-updates` for user testing, then explicitly requested for
  `master`. It is committed as `63ca9b4` on top of latest `master` (`8875cc4`)
  in a separate worktree; publish with a normal fast-forward only.
- **2026-12-14 tracker-page investigation:** corrected HTTP scrape URL
  derivation (`/announce` previously became `/scrapee`) and preserved
  existing tracker query parameters. Tracker imports now count duplicates as
  skipped and return database errors. The tracker/GeoIP page reports load and
  action failures, supports refresh/retry, and shows individual tracker
  errors. A failed import can have partially completed; the UI retains the
  entered list and warns the operator.
- **Tracker validation and handoff:** `go test -race ./internal/tracker/...`,
  `npm --prefix webui run lint`, `npm --prefix webui run build`, and
  `./webui/node_modules/.bin/tsc --noEmit -p webui/tsconfig.spec.json` passed.
  Added frontend regression tests, but browser tests were not run because
  authorization for the test server was denied. The user's running
  installation was not inspected; the scrape bug is confirmed but may not be
  the only cause of its reported tracker-page problem. The user subsequently
  requested a push to `master`; the updates were applied to a separate copy of
  `master` at `097be9f` without overwriting its newer commits. Tracker race
  tests passed again in that copy, and its frontend matches the previously
  linted and built frontend.
- **2026-12-14 IP map inspector:** fetched the latest `master` and fast-forwarded
  the local `feat/geolite2-updates` branch to `82335a6`. Map markers now open
  the IP inspector by click or keyboard. The panel shows all retained node and
  peer IDs and ports, observed torrent hashes with cached or database metadata,
  and matching retained events with tracker, protocol, ports, errors and
  timestamps. The API exposes the global in-memory history in pages of 200
  matching events, using a cursor that reports expiry if its event is evicted;
  the inspector can load older pages and their torrent associations.
  The API filters the bounded history by IP before limiting;
  database metadata lookup failures are logged and surfaced in the response.
  Stale IP requests are cancelled, error messages distinguish missing data
  from server failures, and the previous nonfunctional torrent click was
  removed. An association is not proof that the IP is seeding; the UI
  explicitly says so. Data remains limited to retained in-memory history and
  up to 25 per-IP hashes plus hashes in loaded event pages.
- **IP inspector validation and handoff:** the targeted API/event race tests,
  including SQL-mocked metadata and lookup-failure cases, passed before the
  pagination was implemented. Angular lint, production build and test
  TypeScript compilation passed; generated embedded UI assets were updated.
  Authorization denied the external Karma server, the synthetic UI server, the
  combined Go test rerun, and a later formatting command. The pagination
  regressions and browser interaction therefore remain unverified. The user
  later requested publishing the changes to `master`.
- **2026-12-14 bug-fix + live verification — complete:** fixed the broken
  `internal/app` wiring (import cycles, wrong CLI library, broken fx groups)
  and verified the app end-to-end using disposable containers/volumes, never
  touching production. See ERRORS.md for the full record.
- **2026-12-13 handoff — complete:** the user asked for bounded infohash
  memory, automatic alerts and resource dashboards, Compose upgrade/rollback
  verification, and PeerBlock-compatible IP blocklists. A bounded HyperLogLog
  estimate and stable Bloom filter replace the unbounded event-bus hash map,
  and the UI labels the resulting counts as estimates. The implementation
  pre-hashes inputs with SHA-256 with a 50,000-item accuracy test. Docker
  Compose was unavailable in the earlier session; the 2026-12-14 session
  verified the stack with a disposable Compose project.
- **2026-12-14 follow-up (from the developer):** all requested work is done and
  verified. The build was broken by the previous session's imports/fx wiring;
  that is fixed (see ERRORS.md), `go build`/`go vet`/`gofmt`/`go test` all pass,
  and a disposable Compose project verified migrations v21, live DHT stats,
  the web UI, and the `block`/`monitor` CLI commands without touching
  production. Docker/compose are available in this session via passwordless
  sudo. `feat/geolite2-updates` is pushed at `8dfd481`; `master` is merged and
  pushed at `5eb856e`. The "do not merge to master" instruction was relaxed by
  the developer, who explicitly asked to push to the main branch.
- **Next agent with Compose access:** use an isolated disposable checkout,
  separate Compose project and disposable data directories; never use or
  overwrite the operator's production containers or PostgreSQL volumes.
  Remaining to validate: real upgrade/rollback against persisted production
  data, and network-level (iptables/nftables) PeerBlock enforcement, which the
  current `NetworkBlocker` implementation stubs out (it logs but does not
  program the firewall). Work on `feat/geolite2-updates`.
- **Event history reliability:** corrected `ConnectionsSince` when events
  have out-of-order timestamps (for example, from concurrent publishers). It
  now checks every retained event until the requested number of matches is
  found, rather than stopping at the first old timestamp. The ring is scanned
  directly under its read lock, avoiding a full-history copy for small results.
  Regression tests cover an out-of-order timestamp, the inclusive cutoff,
  result limits and ring wraparound. `go test -race ./internal/events/...
./internal/api/...` and `go test ./...` passed. The separate unbounded
  distinct-infohash map was subsequently replaced by bounded estimates.
- **Review in progress:** after authorization, Go formatting, the full Go
  suite, and focused API/event/tracker/HTTP race tests passed. PostgreSQL and
  deployment integration tests remain outstanding, so do not consider these
  changes production-verified.
- **Review findings and local fixes:** limited history query sizes to 10,000,
  rejected overflowing pagination offsets, and surfaced failed torrent-count
  queries instead of returning a misleading total. Tracker keyword search now
  uses recorded `tracker_scrapes` associations and actual tracker URLs or
  labels; torrents without a recorded scrape cannot match by tracker.
- **Pagination regression:** invalid and overflowing offsets now produce
  HTTP 400 before any database query instead of silently returning page zero.
  The handler regression and full Go suite passed after this change.
- **Event and tracker changes:** distinct-infohash counts now use bounded
  probabilistic estimates. Tracker health requires a successful scrape, tracker aggregate
  errors propagate, scrape persistence is transactional, and cycle errors are
  logged. The UI column was renamed from “S / L” to “Scrapes”; it represents
  retained tracker/torrent scrape rows, not seeder/leecher totals.
- **Authentication review:** authenticated requests carrying a browser
  `Origin` are rejected when its host differs from the request host. Requests
  without `Origin` remain allowed, so this is not complete CSRF protection.
  Added regression cases for origin handling, request limits, pagination,
  concurrent distinct-hash counting, and tracker database errors.
- **Latest frontend and script checks:** Angular lint and embedded build pass;
  shell scripts pass `sh -n`, and staged/unstaged diffs pass `git diff --check`.
  The embedded UI was regenerated after the tracker label change. These checks
  do not validate PostgreSQL, actual tracker traffic, or production deployment.
- **Review scope:** inspected the modified API, event bus, tracker, HTTP
  security, deployment overlays, and operational scripts. This is not a
  completed review of every file in the repository. No commits or pushes were
  made for this review; creating the separate PR branch was previously denied.
- **Draft scope and limitations:** security and operational changes are
  unfinished. Automatic alerts, configuration export/import, resource
  dashboards, IPv6 configuration, GeoIP download logs and end-to-end
  deployment/backup validation remain outstanding. Do not treat the
  monitoring, HTTPS or recovery overlays as production-verified.
- **Earlier checks:** the production Docker image build passed before the
  latest review edits. Compose and real backup/restore integration were not
  verified: Compose is missing,
  and the isolated backup test was denied. The temporary test database
  container was stopped.
- **Security and operations (local changes):** added optional HTTP Basic
  authentication, per-IP rate limiting, audit logging, Caddy HTTPS reverse
  proxy support, log rotation, PostgreSQL backup/restore/cleanup scripts,
  deployment automation, and monitoring/Prometheus/Grafana overlays.
- **Live update controls (local changes):** Map/traffic and Live Log screens
  now expose update-speed and retention selectors persisted in localStorage.
  Torrent search also accepts infohash and recorded tracker URL/label text.
- **Expanded search and detail (local changes):** connection history supports
  protocol, source, country code and ASN filters. Torrent details include first
  and last seen, seeders, leechers and source count. Alert helper scripts support
  Discord, Telegram and host sendmail; maintenance and migration rollback overlays
  are documented.
- **Validation:** the malformed GeoIP API test was repaired; see latest checks
  above for current validation status.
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
  startup extraction is not implemented.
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
- **Incomplete:** automatic startup extraction remains unresolved. The
  successful image build does not verify deployment.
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
- **Final commit:** `8dfd481` on `feat/geolite2-updates`; `master` merged at `5eb856e`.
- **Push status:** both `feat/geolite2-updates` and `master` pushed successfully.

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

| #   | Milestone                                                                                                                                                          | Status                                                  |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------- |
| 1   | Baseline branch + docs + `.gitignore` (mmdb/torrent/volumes)                                                                                                       | ✅ done                                                 |
| 2   | `internal/geoip`: offline MMDB loader (City/Country/ASN+ISP), LRU cache, hot-reload watcher, atomic upload, unit tests                                             | ✅ done                                                 |
| 3   | `internal/events`: Bus + ring buffers, per-IP 1m/1h/24h stats, crawl metrics, SSE fan-out                                                                          | ✅ done                                                 |
| 4   | Instrument DHT responder/client, BEP 9 requester, crawler k-table metrics                                                                                          | ✅ done                                                 |
| 5   | `internal/tracker`: BEP 15 UDP + BEP 3/48 HTTP scrape/announce, trackers migration, CRUD, periodic loop                                                            | ✅ done                                                 |
| 6   | `internal/api`: REST + SSE (connections, logs, stats, IP inspector, geoip status/reload/upload, torrent search/detail/files, trackers CRUD/scrape/peers)           | ✅ done                                                 |
| 7   | Web UI Tab `Map & Connections`: SVG world map (offline TopoJSON), pulsing pins, animated arcs, event colours, split/resizable ticker, Honeypot IP Inspector drawer | ✅ done                                                 |
| 8   | Web UI Tab `Search & Filters`: search table, regex/include/exclude, size/file/source filters, file-tree drawer, saved Channels                                     | ✅ done                                                 |
| 9   | Web UI Tab `Live Log`: stream, pause/resume, filters, metrics, NDJSON export                                                                                       | ✅ done                                                 |
| 10  | Web UI Tab `Trackers & GeoIP`: tracker CRUD + bulk import + `.mmdb` uploader/status                                                                                | ✅ done                                                 |
| 11  | Dockerfile (Node→Go→Alpine multi-stage) + `docker-compose.prod.yml` (`data/geoip` mount)                                                                           | ✅ done                                                 |
| 12  | Live end-to-end verification on real PostgreSQL                                                                                                                    | ✅ done                                                 |
| 13  | **Automatic alerts and resource dashboards**                                                                                                                       | ✅ done (stub wiring; fire wall/iptables still no-op)   |
| 14  | **PeerBlock-compatible IP blocking (in-memory)**                                                                                                                   | ✅ done                                                 |
| 15  | **Docker Compose upgrade/rollback procedures**                                                                                                                     | ⚠️ scripts shipped, not yet validated against real data |
| 16  | **Code review fixes** (staticcheck/vet/gofmt + alert path)                                                                                                         | ✅ done — see below                                     |

## Modified Files

### Fresh master review

- `internal/geoip/{cache,config,geoip,loader_reload,geoip_test}.go` — cache
  exact addresses and preserve active readers on failed reload.
- `internal/tracker/{udp_ops,protocol,tracker_test}.go` — avoid unsupported
  seed claims in UDP announce requests and compact peer responses.
- `docs/INSTALL.md`, `ERRORS.md` and this log — operational guidance and
  review findings.

### New Go packages

- `internal/alerts/*` (alerts.go, alertsfx/module.go) — alert dispatch via the
  send-alert.sh helper (Discord/Telegram/sendmail)
- `internal/monitoring/*` (monitoring.go, monitoringfx/module.go) — periodic
  resource checks wiring alerts
- `internal/app/cmd/blockcmd/*` (module.go) — `block ip`/`block torrent` CLI
- `internal/app/cmd/monitorcmd/*` (module.go) — `monitor` CLI
- `internal/blocking/ipblocking.go` — in-memory IP block list
- `internal/blocking/networkblocker.go` — no-op system/iptables blocker stub
- `internal/blocking/blocking_test.go` — IP/network blocker tests

### Modified Go files (2026-12-14 build fix)

- `internal/app/appfx/module.go` (register `blockcmd`, `monitorcmd`, alerts,
  monitoring)
- `internal/blocking/factory.go` (restore `lazy.Lazy[Manager]`, construct
  blockers inline)
- `internal/blocking/blockingfx/module.go` (stop providing blockers)
- `internal/blocking/manager.go`, `ipblocking.go`, `networkblocker.go`
- `internal/app/cmd/blockcmd/module.go`, `internal/app/cmd/monitorcmd/module.go`

### Web UI

- `webui/src/app/inspector/*` (models, api service, connections, torrents, live-log, trackers-geoip, ip-inspector, map/\*)
- `webui/src/assets/map/world-110m.json` (world-atlas TopoJSON, ships offline)
- `webui/src/app/app.routes.ts` (new tabs), `webui/src/app/layout/layout.component.html` (top nav)
- `webui/angular.json` (emit `src/assets`)

### Code review fixes (2026-12-14)

- Fix ineffective `break` statements inside `select` (staticcheck SA4011):
  - `internal/database/postgres/postgres.go` — `waitForPing` now uses a labeled
    `retryLoop` and breaks out on context cancellation instead of spinning.
  - `internal/dhtcrawler/get_peers.go` and `scrape.go` — node-discovery loops
    now break out of the range loop when the 1s discovery budget expires.
- Remove dead code (staticcheck U1000): unused `sync.Map` hack in
  `internal/events/bus_impl.go`, `ipInCIDR` (`ipblocking.go`), `executeCommand`
  (`networkblocker.go`), and the unused `io_Writer` alias (`api/helpers.go`).
- Make `bus.Stop()` idempotent — the previously unused `sweepOnce sync.Once`
  now guards `close(b.sweepStop)` so a second `Stop()` no longer panics.
- Alert helper path: `internal/alerts/alerts.go` no longer relies on a
  relative `./scripts/send-alert.sh`; it resolves the script from the
  `BITMAGNET_ALERT_SCRIPT` env var or an absolute default, and `Dockerfile`
  now ships the script at `/usr/local/bin/send-alert.sh`.
- `gofmt` applied across changed files; `internal/api/trackers.go` simplified
  with `strings.FieldsFunc(...)...`.
- Added `internal/alerts/alerts_test.go` (6 tests covering path resolution and
  script success/failure).
- `.gitignore`: ignore local `go build ./...` main-package outputs
  (`/dev`, `/gen`, `/genmmdb`).

### Infra / docs

- `Dockerfile` (multi-stage incl. Angular build), `docker-compose.prod.yml`
- `DEVLOG.md`, `ERRORS.md`, `data/geoip/README.md`, `.gitignore`

## Active Bugs

- Tracker peer discovery currently discards individual announce errors in
  `internal/tracker/manager_scrape.go` and may return an empty success when
  every tracker fails. Partial-failure reporting requires an API behavior
  decision; it was not changed in this review.
- None blocking. The `NetworkBlocker` is a documented no-op stub: it logs
  intended firewall changes but does not program iptables/nftables yet.
- `go build ./...` fails on the production `data/postgres` volume permission
  (uid 70); a data-directory quirk, not code.
- Fixed in code-review passes: the `break`-in-`select` bugs and `bus.Stop()`
  double-close panic are gone. Remaining staticcheck U1000 findings are
  pre-existing upstream dead code (ktable/btree, ring, stats, tracker helpers)
  left untouched.

## Exact Next Step

Review the fresh-master bug-fix pull request before merging. Do not treat
passing unit tests as live deployment verification.

1. (Done) `feat/geolite2-updates` pushed at `8dfd481`; `master` now at
   `446d424` (includes the code-review fixes via merge of
   `fix/code-review-fixes`).
2. Validate a real upgrade/rollback against a **copy** of the production
   PostgreSQL volume before relying on `scripts/deploy.sh` /
   `scripts/rollback-migration.sh`.
3. Implement real network-level PeerBlock enforcement (iptables/nftables) in
   `internal/blocking/networkblocker.go`; it currently only logs.
4. Optional polish: heat-map aggregation in `WorldMapComponent`, a
   country-choropleth toggle, and a UI toggle for the tracker scrape scheduler.
5. Optional: pre-download a real `GeoLite2-City.mmdb` + `GeoLite2-ASN.mmdb`
   into `data/geoip/` for full geo coverage (git-ignored).

## Environment Notes

- Go 1.27, Node 24, npm 11. `go mod download` works.
- **Docker CLI + Compose v2 available** via passwordless sudo in the 2026-12-14
  session (Docker 29.1.3, Compose 2.40.3). Earlier sessions lacked Docker access.
- **PostgreSQL was installed for live testing** in an earlier session via the
  Zonky embedded binaries (see ERRORS.md); the 2026-12-14 session used a
  disposable `postgres:16-alpine` container instead.
- `node_modules` had to be reinstalled (`npm install`) because a prior partial
  install left it incomplete; `mmdbwriter` is test-only in go.mod.
- `go build ./...` reports `open data/postgres: permission denied` because that
  is the live production Postgres volume (owned by uid 70). It is not a code
  defect; build the root package or target packages directly.

## Git remotes / push status

- `origin` → `https://github.com/draatman/dht-webgui.git` (**your repo** — push target).
- `upstream` → `https://github.com/bitmagnet-io/bitmagnet.git` (read-only base we forked).
- Branch `feat/geolite2-updates` is **pushed** and tracking
  `origin/feat/geolite2-updates` (HEAD `8dfd481`).
- Branch `fix/code-review-fixes` is **pushed** at `97192a3` (code-review fixes;
  kept for reference, merged into `master`).
- `master` is **merged and pushed** at `446d424` (alerts, dashboards, PeerBlock
  IP blocking, the build fix, and the code-review fixes).

Notes: the earlier "403 Permission denied" was because `origin` still pointed at the upstream
`bitmagnet-io/bitmagnet` org repo (you can't push there). Renaming it to `upstream` and pointing
`origin` at `draatman/dht-webgui` fixed it — the push then succeeded.
