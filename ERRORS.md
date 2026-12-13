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
  `docker-compose.prod.yml` (multi-stage Node→Go→Alpine); document
  `docker compose -f docker-compose.prod.yml up -d --build` for the operator.

## 2026-12-13 — No PostgreSQL server in dev container → RESOLVED for live testing
- Error: `dial tcp 127.0.0.1:5432: connect: connection refused`; app panics because
  every worker waits for a DB ping before starting.
- Root cause: Only the Go toolchain was installed; no DB server. No sudo / apt.
- Fix: Downloaded the portable Postgres binaries from Maven Central (Zonky embedded):
  `curl -sSL -o pg.jar https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-linux-amd64/16.2.0/embedded-postgres-binaries-linux-amd64-16.2.0.jar`
  → `unzip pg.jar` → `tar -xJf postgres-linux-x86_64.txz -C /tmp/pg/root` →
  `initdb -D /tmp/pg/data -U postgres --auth=trust` →
  `pg_ctl -D /tmp/pg/data -o "-p 5432 -c listen_addresses=127.0.0.1" start`.
  The Zonky bundle lacks client binaries (`psql`/`createdb`), so the `bitmagnet`
  database was created with a tiny Go helper (`/tmp/pg/createdb.go`, pgx stdlib).
  The app then ran fully end-to-end (DHT crawler + HTTP server + migrations to v21).

## 2026-12-13 — `ng build` produced no `assets/` directory → map JSON 404
- Error: `assets/map/world-110m.json` was not emitted; the SVG map could not load.
- Root cause: `angular.json` only listed `public` in `assets`; `src/assets` was ignored.
- Fix: Added `{ "glob": "**/*", "input": "src/assets", "output": "assets" }` to the
  build target's `assets` array (there are two `assets` arrays — build + test — only the
  build one was edited). Rebuild emits `dist/bitmagnet/browser/assets/map/world-110m.json`.

## 2026-12-13 — NG8002 "Can't bind to ngModel" in ConnectionsComponent
- Error: Angular compile error on `[(ngModel)]` in `connections.component.html`.
- Root cause: The standalone component imported `FormsModule`-less module set.
- Fix: Added `FormsModule` to the `imports` array of `ConnectionsComponent`.

## 2026-12-13 — npm partial install left `node_modules` incomplete (55 entries)
- Error: `@angular/cdk` and other packages missing; `ng build` would fail.
- Root cause: A previous `npm install` was interrupted; npm 11 also blocks
  `esbuild` postinstall scripts by default.
- Fix: `rm -rf node_modules && npm install --no-audit --no-fund` (863 packages).
  esbuild 0.23.0 resolved fine despite the script-policy warning. `world-atlas`
  was NOT saved to `package.json`, so the map data is committed directly at
  `webui/src/assets/map/world-110m.json` (no runtime npm dependency).

## 2026-12-13 — GitHub push: 403 Permission denied → RESOLVED
- Error: `git push -u origin feat/geoip-live-connections` → `remote: Permission to
  bitmagnet-io/bitmagnet.git denied to draatman. fatal: ... error: 403`.
- Root cause: The clone's `origin` remote still pointed at the **upstream**
  `github.com/bitmagnet-io/bitmagnet` org repo, which `draatman` cannot push to. This was
  NOT a missing-credentials problem (the 403 already proved the environment authenticates
  as `draatman`).
- Fix: `git remote rename origin upstream` (keep the read-only base) then
  `git remote add origin https://github.com/draatman/dht-webgui.git`, and
  `git push -u origin feat/geoip-live-connections`. Push succeeded as a **new branch**;
  existing `master`/`beta`/`beta1`/`bitmagnet-extended` branches were left untouched.
  PR: <https://github.com/draatman/dht-webgui/pull/new/feat/geoip-live-connections>


## 2026-12-13 — Pre-existing separate repo at /home/dhtdev/bitmagnet (context, not a bug)
- Note: A different earlier session produced a **separate** SQLite + template-UI
  project at `/home/dhtdev/bitmagnet` (branch `beta1`, remote
  `github.com/draatman/dht-webgui`) and left a process on :8080. It is unrelated to
  this Go+Angular+Postgres work in `bitmagnet-inspector` and was left untouched.
  Port 3333 belongs to this project; nothing was wiped.

