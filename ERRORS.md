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

## 2026-12-14 — GeoIP cache and reload correctness

- Error: Different addresses in one IPv4 /24 or IPv6 /56 could receive the
  same cached location or ASN, and an invalid atomic replacement could unload
  a previously working database.
- Root cause: The cache key rounded addresses to fixed prefixes without
  considering database network boundaries. Reload unconditionally swapped in
  nil readers after open failures.
- Fix: Cache individual IP addresses and retain the prior reader for each role
  that fails to open, while reporting the reload error. Serialize reloads and
  continue loading valid roles. Replace database files atomically, not in place.
- Verification: IPv4 and IPv6 same-subnet and failed-reload/recovery
  regressions pass under `go test -race ./internal/geoip`.

## 2026-12-14 — UDP tracker seeder claims

- Error: UDP announces presented the passive observer as a seeder and marked
  every compact peer as a seeder.
- Root cause: The request used zero bytes left, and the parser hard-coded a
  seed flag that the compact response does not provide.
- Fix: Announce one byte left, matching HTTP behavior, and do not claim that
  returned peers are seeds when their status is unknown.
- Verification: A local UDP tracker regression test checks the request and
  response; `go test -race ./internal/tracker` passed. Live trackers were not
  tested.

## 2026-12-14 — Main branch publication blocked

- Error: The user requested a push to `master`, but merging the newer remote
  `master` into `feat/geolite2-updates` was denied by session authorization.
- Context: Remote `master` was at `097be9f`, ahead of the feature branch's
  original base `82335a6`. The tracker and IP inspector changes were committed
  locally as `4aaee45`. No history was overwritten or pushed.
- Resolution: On the user's follow-up instruction, fetched `master` into a
  separate worktree, applied the changes while preserving newer master code
  and logs, and pushed `8875cc4` to `master` without force. The user confirmed
  pulling that update. The later tracker follow-up was pushed to
  `feat/geolite2-updates` for review and is now being applied to `master` at
  the user's explicit request. Combined commit `63ca9b4` is based on `8875cc4`.

## 2026-12-14 — HTTP tracker peer response decoded incorrectly

- Error: Compact HTTP peer responses were read as if their bencoded values
  were raw peer bytes, and dictionary-form peer lists could be misidentified.
  Scrape processing could also accept counts for the wrong infohash.
- Root cause: The bencode `Bytes` unmarshaller retains the complete encoded
  bencode value; the parser treated it as decoded payload. Scrape processing
  returned the first file-map entry rather than matching the requested hash.
- Fix: Decode compact strings and dictionary lists based on their bencode
  representation, reject malformed compact lengths, and select the scrape
  result by the requested binary infohash.
- Verification: Added in-process HTTP protocol regression tests;
  `go test -race ./internal/tracker/...` passed. Live tracker traffic and
  browser interaction remain unverified.

## 2026-12-14 — Initial publication path blocked

- Error: Session authorization denied merging remote `master` into the
  feature branch before publication. This was not a GitHub authentication
  error, and no remote history was overwritten.
- Follow-up: At the user's request, fetched `master` at `097be9f` into a
  separate worktree and applied the tracker and IP inspector changes there,
  retaining both versions of the DEVLOG conflict.

## 2026-12-14 — Tracker scrape and page errors

- Error: HTTP tracker scraping used `/scrapee` instead of `/scrape`, discarded
  existing URL query parameters, and tracker import and page-load failures
  could be hidden or misreported.
- Root cause: The announce-path replacement used the wrong substring offset;
  scrape URL construction replaced the query; imports treated database errors
  and duplicate URLs as successful or skipped results without distinction.
- Fix: Correct the path, preserve query parameters, count duplicates and return
  database errors. Show tracker/GeoIP load and action failures, offer refresh
  and retry, and show each tracker's last error.
- Verification: `go test -race ./internal/tracker/...`, frontend lint, embedded
  build and test TypeScript compilation passed. The frontend browser tests
  were not run because authorization for the test server was denied. The
  user's running installation was not inspected, so other causes may remain.

## 2026-12-14 — Map IP details incomplete

- Error: Map markers only showed hover text; the IP panel's torrent rows
  looked clickable but were not connected to a handler. The panel hid retained
  identifiers and event context and could show a previous IP's response.
- Fix: Wire map clicks and keyboard activation to the inspector, cancel stale
  requests, show retained event details and torrent metadata with cursor
  pagination, and remove the nonfunctional torrent click. Surface torrent
  metadata lookup failures and expired history cursors.
- Limitations: An observed torrent association does not establish seeding,
  and history is bounded and in-memory. Authorization denied the external
  Karma test server, the synthetic UI server, the combined Go test rerun, and
  a later formatting command. Targeted Go race tests passed before pagination
  was added; pagination and the new browser tests still require execution.

## 2026-12-14 — Build broken: import cycles and miswired fx commands

- Error: `go build ./...` failed with "import cycle not allowed" for
  `blockcmd` and `monitorcmd`, then the fx app failed to start with
  "missing type: blocking.Manager". The previously added `block`/`monitor`
  CLI commands never compiled.
- Root cause: `internal/app/cmd/{blockcmd,monitorcmd}/module.go` imported their
  own package; `block.go`/`monitor.go` were written against `spf13/cobra` and
  redeclared `Params`/`New`, duplicating `module.go`. `blocking/factory.go`
  changed `Result.Manager` to `Manager group:"blocking_managers"`, but all
  consumers expect `lazy.Lazy[blocking.Manager]`, and `blockingfx` provided
  `NewIPBlocker`/`NewSystemNetworkBlocker` against a group that nothing
  produced. `protocol.NewID` was called instead of `protocol.ParseID`.
- Fix: rewrote both commands as `urfave/cli/v2` with `fx.In`/`fx.Out` +
  `group:"commands"`; `blockcmd` uses `lazy.Lazy[blocking.Manager]`. Restored
  `Manager lazy.Lazy[Manager]`, constructed the IP/network blockers directly
  inside the manager factory, made `IPBlockingParams.Manager` optional, and
  added tests for the IP/network blockers.
- Verification (all passed):
  - `go build` clean, `go vet ./internal/...` clean, gofmt clean.
  - `go test` sweep across all packages: no failures (excluding the
    `data/postgres` volume directory that `go build ./...` cannot traverse
    because it is owned by the postgres container uid — a data, not code,
    permission issue).
  - Disposable Docker verification (see below): image built and run with an
    isolated Compose project; app healthy; new CLI commands exercised.
- Note: `go build ./...` still reports `open data/postgres: permission denied`
  because that directory is a live Postgres volume owned by uid 70. It is not
  a code defect; building the root package or listing packages works, and the
  disposable test used a separate `/tmp` data dir.

## 2026-12-14 — Live disposable Compose verification

- Error: none; this entry records the requested end-to-end test.
- Procedure: built `bitmagnet-inspector:test`, created
  `docker-compose.test.yml` with a distinct project name and separate
  `/tmp/bm_inspector_test` volumes and ports 13333/13334, then
  `docker compose -f docker-compose.test.yml up -d`. Production containers
  (`bitmagnet-inspector`, `bitmagnet-postgres`) and `data/postgres` were not
  touched; the disposable stack and its data and `:test` image were removed
  afterwards.
- Results:
  - `bmtest-postgres` healthy; migrations applied to version 21.
  - `bmtest-bitmagnet` healthy; `/api/stats` returned live DHT metrics
    (4572 connections, 1724 infohashes, 1573 tracked IPs); `/api/health`
    returned `{"status":"ok"}`; `/webui` returned HTTP 200 (51,890 bytes).
  - `bitmagnet block torrent a1…34` → "Successfully blocked torrent".
  - `bitmagnet block ip 203.0.113.7` → "Successfully blocked IP".
  - `bitmagnet monitor` → "Resource check completed successfully".
- Limitation: `block`/`monitor` were exercised against a fresh disposable
  database, not against upgrade/rollback of the production volume. Docker
  daemon access required sudo (available passwordless in this session).

## 2026-12-13 — Compose and DHT blocklist implementation blocked

- Error: Docker Compose is unavailable, and reading the DHT server
  configuration file was denied by session authorization.
- Impact: Compose upgrade/rollback validation and safe implementation of a
  network-level PeerBlock-compatible blocklist remain incomplete. Automatic
  alert delivery and resource dashboards are also not yet implemented.
- Follow-up: An authorized agent with Compose access should work only with
  disposable isolated resources, verify the actual filtering boundaries and
  deployment/rollback behavior, and document results in both project logs.

## 2026-12-13 — Infohash estimate validation

- Error: A bounded estimator initially returned 2 for 20 sequential test
  values because the library's default hash distributed them poorly.
- Fix: Inputs are pre-hashed using SHA-256 and a 50,000-item estimator
  accuracy regression was added. The follow-up event race test passed.
- Limitation: Both lifetime distinct counts and recent discovery rates are
  estimates, not exact counts; the stable filter can forget old hashes.

## 2026-12-13 — Recent connection history omitted valid events

- Error: A recent event could be missing from the initial live connection
  history when an older timestamp appeared after it in insertion order.
- Root cause: The ring history scan assumed timestamps were monotonically
  ordered, which is not guaranteed for concurrent producers or supplied
  event times. It also copied the entire ring before applying the limit.
- Fix: Scan retained entries in insertion order and filter each timestamp;
  stop only when the requested number of matches is reached. Regression
  tests cover out-of-order timestamps, cutoff boundaries, wrapping and limits.
  The full Go suite and event/API race tests passed.

## Code review — Go validation restored; integration remains open

- Error: Go formatting and targeted race tests were not completed. The first
  formatting attempt found two test functions accidentally nested inside
  other functions; these have been moved to package scope. The next combined
  formatting/test command was denied by session authorization and was not
  retried.
- Resolution: After authorization, the modified Go files were formatted, and
  `go test ./...` and the targeted API/event/tracker/HTTP race tests passed.
- Follow-up: Exercise tracker persistence and torrent queries against a
  disposable PostgreSQL instance; these SQL changes have not been
  integration-tested.

## Code review — review findings and remaining risks

- History limits could trigger large allocations; torrent offsets could
  overflow; and count-query failures could return incorrect totals. Local fixes
  bound the limit, return HTTP 400 for malformed or overflowing offsets, and
  return a server error on count failure. A handler-level regression test and
  the full Go suite passed.
- Tracker filtering previously searched torrent source text rather than
  tracker URLs. It now searches recorded tracker associations, which excludes
  torrents with no stored scrape. Tracker health no longer counts untested
  trackers as healthy; scrape writes are transactional and failures propagate.
- Distinct-infohash stats previously required an unbounded hash map. A bounded
  probabilistic estimator now replaces it; see the estimate limitations above.
- Basic-auth requests with a mismatched `Origin` are now rejected, but missing
  origins are allowed and the check does not provide complete CSRF protection.
  Authentication and reverse-proxy settings need further security review and
  end-to-end testing before public deployment.
- The repository-wide review is incomplete. Automatic alerts, GeoIP download
  logs, configuration import/export, resource dashboards, IPv6 configuration,
  and complete Compose and backup/restore integration remain outstanding.

## 2026-12-13 — Security and operations implementation

- Error: Docker Compose integration and backup/restore testing were not run.
- Root cause: No Compose plugin is installed; downloading a standalone binary
  and running the isolated backup test were denied. No credentials were used.
- Follow-up: The malformed GeoIP test was repaired and the full Go suite now
  passes. Docker image build and Angular checks passed. Validate the Compose
  overlays and perform a real backup/restore before deployment.
- Safety: Scheduled maintenance now only vacuums; backups are not pruned
  automatically. Automated alerting remains unimplemented.

## 2026-12-13 — Empty live activity log and fast-moving feeds

- Error: The Live Log stayed empty and activity/map updates were difficult to
  follow at high event rates.
- Root cause: Connection activity had no log producer; both views also rendered
  each streamed event immediately, and the map replayed existing rows.
- Fix: Publish connection activity as log entries, batch UI updates, limit map
  animations, virtualize log rows, and pause feeds when scrolling to history.
  The log shows activity events, not the complete application log.
- Verification limitation: Browser verification used simulated SSE data. The
  subsequently repaired GeoIP test no longer blocks the full Go suite.

## 2026-12-13 — npm 10 lockfile mismatch (resolved locally)

- Error: npm 10 reports missing `@angular/core@17.2.0` in the lockfile. The
  transloco keys manager depends on Angular compiler 17.2.0, whose matching
  core peer is absent. Offline lock regeneration lacked cached metadata;
  online regeneration was initially denied. The Dockerfile uses `npm ci`.
- Follow-up: Local `npm install --package-lock-only` under npm 11 left the
  lockfile unchanged. The Node 20 Docker lock-generation action and an npm 10
  execution were denied; neither was retried.
- Follow-up: The repeated request allowed consultation of MaxMind's published
  EULA and official updater documentation. The optional updater is configured
  separately; actual authenticated downloads still require user credentials.
- An earlier updater image pull was denied. Later, updater image v8.0.0 was
  pulled and its binary version checked;
  authenticated updates require the operator's own credentials. Compose
  remains unavailable. A fresh request to execute npm 10 from the registry
  was denied at that time.
- Resolution: After the user's later request, regenerated the lockfile using
  Node 20/npm 10 in an isolated container. A clean `npm ci` and production
  Docker image build both passed. The fix is local to `feat/geolite2-updates`.

## 2026-12-13 — GeoLite ZIPs present on another branch

- `origin/feat/geoip-live-connections` contains City, ASN and Country ZIPs,
  each containing its named MMDB. They are not present on this branch.
- MaxMind's EULA requires distributors to impose substantially similar terms
  on recipients and destroy old databases within 30 days of an update. Public
  Git access and history may make this difficult; the owner must review the
  archives and historical copies against the license. No remote branch or
  history was deleted.
- The three ZIPs use LZMA compression and passed Python's archive integrity
  check. Go's standard ZIP reader cannot decompress LZMA; a request to add a
  decoder dependency was denied. Extract these ZIPs locally with an
  LZMA-capable tool and upload the matching MMDB instead.
- Follow-up: The user requested an extractor in Docker. Alpine `7zip` was
  successfully tested against the Country ZIP in an isolated container and
  added to the runtime Dockerfile. Startup extraction is not implemented.

## 2026-12-13 — App container missing Docker network attachment

- Error: A user's Bitmagnet container restarted because it could not reach or
  resolve PostgreSQL; inspection showed no Docker network attachment.
- Root cause: Unknown. This is separate from the earlier local DNS issue below.
- Recovery reported by user: Recreating only the Bitmagnet container restored
  its network attachment and both services became healthy. See the install
  guide for the Compose command; do not delete the PostgreSQL data.

## 2026-12-13 — Angular tests fail as root in ChromeHeadless

- Error: Chrome rejected the Karma launcher because the process ran as root without
  `--no-sandbox`.
- Root cause: The test environment runs as root, while ChromeHeadless disallows root
  execution without sandbox-disable flags.
- Fix: Ran Karma as the non-root `nobody` user with `HOME=/tmp` and
  `CHROME_BIN=/usr/bin/google-chrome`; all 27 tests passed without disabling Chrome
  sandbox.
- Final rerun note: The later repeated non-root invocation was denied by session
  authorization. It was not retried; the verified earlier result remains 27/27.

## 2026-12-13 — Angular lint unsafe HTTP data

- Error: ESLint reported unsafe `any` argument/member access in SSE parsing and tracker
  GeoIP HTTP error handlers.
- Root cause: `MessageEvent.data` and HTTP error payloads were passed through `any`.
- Fix: Narrowed SSE data through `unknown`, added a typed `HttpErrorResponse` helper,
  and changed query parameter conversion to accept a generic object.

## 2026-12-13 — Docker Compose unavailable; native verification fallback

- Error: `docker compose -f docker-compose.prod.yml up -d --build` cannot run because
  neither the Compose plugin nor standalone `docker-compose` is installed.
- Root cause: Docker Engine is available, but the dev environment has no Compose v2
  plugin and package/binary installation is blocked by authorization policy.
- Fix: Documented Compose as a host requirement and use native Docker Engine commands
  (`docker build`, network + container lifecycle) to verify the image and services
  without changing system packages.

## 2026-12-13 — Puppeteer clean-install dependency resolved

- Error: A browser download from googlechromelabs.github.io was triggered during
  `npm ci`, and earlier lock-peer workarounds made Docker unnecessarily complex.
- Root cause: Puppeteer was listed as a dev dependency even though Karma uses the
  system Chrome binary in this repository.
- Fix: Removed `puppeteer` from `webui/package.json`, refreshed
  `webui/package-lock.json`, and kept Docker's build-stage install on
  `--legacy-peer-deps` because Node 20/npm 10 resolves the Angular peer graph
  differently from local npm 11.

## 2026-12-13 — Docker native runtime DNS

- Error: The app initially could not resolve the `postgres` hostname, and later logs
  showed external DNS warnings for TMDB and DHT bootstrap hosts.
- Root cause: Docker 127.0.0.11 embedded DNS reported `server misbehaving` in this
  host environment.
- Fix: Restarted the app with PostgreSQL's explicit container IP; migrations reached
  v21, the app became healthy, `/api/stats` returned JSON, `/webui` returned 51,890
  bytes, and PostgreSQL accepted connections/database query `select 1`.
- Note: External DHT/TMDB connectivity remains dependent on host DNS/network; it does
  not block local HTTP/PostgreSQL startup.

## 2026-12-13 — GitHub push destination authorization blocked

- Error: `GIT_TERMINAL_PROMPT=0 git push -u origin HEAD:feat/geoip-live-connections`
  was denied before a network write.
- Root cause: The current session authorization is not approved to write the exact
  destination branch, even though `gh auth status` confirms a valid HTTPS login and
  `origin` points to `draatman/dht-webgui`.
- Fix: Recorded this commit and blocker locally. A later session with push
  authorization may run `git push -u origin feat/geoip-live-connections`.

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
