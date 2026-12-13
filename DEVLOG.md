# DEVLOG

This file is the single source of truth for resuming work. Any agent should read
`DEVLOG.md` (state) and `ERRORS.md` (known failures + fixes) first.

Workflow rules:
- Update this file whenever the status, modified files or next step changes.
- Commit and push at least every 2 hours and after every working milestone.
- Never commit large/binary artefacts: MaxMind/DB-IP `.mmdb`, saved `.torrent`
  archives and Postgres/redis volumes are git-ignored (see `.gitignore`).

---

## Current status

- **Phase:** 1 — Baseline
- **Branch:** `feat/geoip-live-connections`
- **State:** ✅ Baseline files created (`DEVLOG.md`, `ERRORS.md`,
  `data/geoip/README.md`, `.gitignore` hardened), branch cut from upstream
  `main` @ `v0.10.1-beta.1`.
- **Build health:** upstream, unmodified (pending first verification run).

## Milestones

| # | Milestone | Status |
|---|-----------|--------|
| 1 | Baseline branch + docs + `.gitignore` | ✅ done |
| 2 | Offline GeoIP MMDB loader + hot reload + status | ⏳ todo |
| 3 | Event hub (ring buffers, hit counters, crawl metrics) | ⏳ todo |
| 4 | DHT/tracker/responder instrumentation (live events) | ⏳ todo |
| 5 | Tracker manager (BEP 15 UDP + BEP 3/48 HTTP) | ⏳ todo |
| 6 | REST + SSE API (`/api/*`) | ⏳ todo |
| 7 | Web UI: Connections tab (map + ticker + IP inspector) | ⏳ todo |
| 8 | Web UI: Torrents tab (search, files, channels) | ⏳ todo |
| 9 | Web UI: Live Log + Trackers & GeoIP tabs | ⏳ todo |
| 10 | Docker image + compose + docs | ⏳ todo |

## Modified files

### Phase 1 (baseline)
- `DEVLOG.md` (new)
- `ERRORS.md` (new)
- `data/geoip/README.md` (new)
- `.gitignore` (hardened for `.mmdb`, `.torrent`, db volumes)

## Next step

Begin **Milestone 2**: implement `internal/geoip` (offline MMDB loader for
`GeoLite2-City.mmdb` / `dbip-city-lite.mmdb` and `GeoLite2-ASN.mmdb` /
`dbip-asn-lite.mmdb`), with hot reload and a status endpoint contract.

## Environment notes

- Go 1.27 available; `go mod download` works (proxy.golang.org reachable).
- Node 24 + npm 9 available (Angular 18 web UI builds locally).
- No Docker CLI and no PostgreSQL server in the dev container: backend is
  validated with `go build ./...`, `go vet ./...` and `go test` on
  unit-testable packages; the UI is validated with `npm run build`.
- No GitHub credentials in the dev container: pushes are prepared locally and
  the exact `git push` command is handed to the operator.
