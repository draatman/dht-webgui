# ERRORS

Known failures, their root cause and the fix. Append a new entry for every
non-trivial error; keep it short and actionable.

Format:

```
## YYYY-MM-DD — <short title>
- Error: <message / symptom>
- Root cause: <why>
- Fix: <what was done>
```

---

## 2026-12-13 — No Docker CLI in dev container
- Error: `docker: command not found` when trying to build the image locally.
- Root cause: The sandbox image does not ship the Docker engine/socket.
- Fix: Validate everything buildable without Docker (`go build ./...`,
  `go test`, `npm run build`) and ship a tested `Dockerfile` +
  `docker-compose.yml`; document `docker compose up --build` for the operator.
  Dockerfile syntax is kept conservative (multi-stage, `golang:1.24-alpine`,
  `alpine:3.21`) so it builds on a stock host.

## 2026-12-13 — No PostgreSQL server in dev container
- Error: Cannot run the app end-to-end locally (`postgres` binary missing).
- Root cause: Only the Go toolchain is installed; no DB service.
- Fix: Backend compilation/type-checking via `go build ./...` + `go vet ./...`,
  and unit tests for packages that do not need a live DB (geoip, events,
  tracker parsing). Integration DB paths remain covered by upstream's tests.

## 2026-12-13 — No GitHub credentials in dev container
- Error: `git push` cannot authenticate (no `gh`, no token, no credential
  helper).
- Root cause: The sandbox has no access to the operator's GitHub account.
- Fix: All work is committed locally on `feat/geoip-live-connections`; the
  operator runs the documented `git push` / PR command with their own
  credentials (or sets `GITHUB_TOKEN` and re-runs the provided snippet).
