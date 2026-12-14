# Install & Run — bitmagnet inspector

A single binary / container that runs an **active DHT crawler**, a **UDP+HTTP tracker
scraper**, an **offline GeoIP/ASN lookup**, a **REST + SSE API** and a **dark 4-tab Web UI**
(live T-Pot-style world map, torrent search, live log, tracker/GeoIP manager).

It needs one external dependency: **PostgreSQL** (13+). Everything else is embedded.

---

## Install on your PC (Docker) — recommended

These steps work on Windows, macOS and Linux. Docker builds the application and
starts PostgreSQL for you; you do not need to install Go, Node.js or PostgreSQL.
You need an internet connection and enough free disk space for the images and data.

### 1. Install the prerequisites

- **Windows:** Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/)
  and [Git for Windows](https://git-scm.com/install/windows). Enable WSL 2 if
  Docker Desktop asks. Open **PowerShell** for the commands below.
- **macOS:** Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/)
  and [Git](https://git-scm.com/install/mac), then open **Terminal**.
- **Linux:** Install [Docker Engine and the Compose plugin](https://docs.docker.com/engine/install/)
  and [Git](https://git-scm.com/install/linux), then open a terminal. If your user
  cannot access Docker, follow Docker's post-install instructions or use `sudo`
  for Docker commands.

Start Docker Desktop (or the Docker service on Linux) and wait until it is running.
Check the prerequisites:

```text
git --version
docker --version
docker compose version
docker info
```

If `docker info` reports it cannot connect, start Docker and try again. Docker
20.10 or later and Compose v2 are required.

### 2. Download and start

Run these commands in PowerShell or a terminal. Choose a folder where you want
to keep the project; the clone creates a `dht-webgui` folder inside it.

```text
git clone --branch feat/geolite2-updates https://github.com/draatman/dht-webgui.git
cd dht-webgui
docker compose -f docker-compose.prod.yml up -d --build
```

The first build downloads dependencies and may take a while. The database is
created automatically and migrations run on startup. If the branch cannot be
found, check that it has been published to GitHub.

**For local testing only:** the included Compose file uses a known PostgreSQL
password. The unauthenticated web UI and API bind to `127.0.0.1`; BitTorrent
ports remain published on all interfaces. Use a firewall and configure
appropriate credentials before any wider deployment.

### 3. Open and check the app

Open **[http://localhost:3333/webui/](http://localhost:3333/webui/)** in your
browser. You can also open **[http://localhost:3333/api/stats](http://localhost:3333/api/stats)**
to see a JSON status response.

For a remote host, run this on your own computer (not on the server):

```bash
ssh -L 3333:127.0.0.1:3333 user@server
```

Keep the SSH session open, then visit `http://127.0.0.1:3333/webui/` locally.
The UI/API have no authentication on this branch: never expose them directly
to the internet. Use a different local port such as `3335:127.0.0.1:3333` if
3333 is already in use on your computer.

From the `dht-webgui` folder, check the containers:

```text
docker compose -f docker-compose.prod.yml ps
docker compose -f docker-compose.prod.yml logs --tail=100 bitmagnet
docker compose -f docker-compose.prod.yml logs --tail=100 postgres
```

The application should show `healthy` after startup and PostgreSQL should be
running. Empty counters or a blank map at first do not necessarily indicate an
error: discovering peers takes time, needs working network/DNS, and location
data requires optional GeoIP databases.

### 4. Stop and start again

Run these from the `dht-webgui` folder:

```text
# Stop the containers without deleting your data
docker compose -f docker-compose.prod.yml down

# Start them again
docker compose -f docker-compose.prod.yml up -d
```

PostgreSQL data lives in `data/postgres`, application data in `data/bitmagnet`,
and optional GeoIP files in `data/geoip`. Keep these folders if you want to keep
your data; do not delete the PostgreSQL directory to troubleshoot a startup.

### Troubleshooting

- **Docker cannot connect:** start Docker Desktop or the Docker service and rerun
  `docker info`. On Linux, also check your user's Docker permissions.
- **Build fails with `Missing: @angular/core@17.2.0 from lock file`:**
  older checkouts contain an incomplete lockfile. Use the updated
  `webui/package-lock.json` from this branch; it was regenerated with Node 20
  and npm 10 and verified with `npm ci` and a Docker build. Preserve local
  changes before switching branches or updating your checkout.
- **Port already in use:** another program may be using 3333, 3334 or 6881.
  Stop that program or change the corresponding **host** port in
  `docker-compose.prod.yml`. For example, `127.0.0.1:3335:3333` makes the UI available at
  `http://localhost:3335/webui/`.
- **App does not open or is unhealthy:** run the `ps` and `logs` commands above.
  Check that PostgreSQL is healthy and wait for migrations to complete.
- **App cannot resolve or reach `postgres`:** first verify PostgreSQL health
  and inspect the app container's `NetworkSettings.Networks` with
  `docker inspect bitmagnet-inspector`. If the app has no network attachment,
  recreating only the app restored connectivity in one reported incident:

  ```bash
  docker compose -f docker-compose.prod.yml up -d --no-deps --force-recreate bitmagnet
  docker compose -f docker-compose.prod.yml ps
  docker compose -f docker-compose.prod.yml logs --tail=100 bitmagnet
  ```

  This preserves PostgreSQL and its data. The cause of the missing attachment
  is unknown; inspect Docker daemon logs if it recurs.

- **No peers or tracker results:** check DNS, internet access and firewall rules.
  Container logs can show failed DNS lookups; allow outbound traffic as needed.
  Inbound UDP ports can improve reach but are not required for this initial test.
- **No locations on the map:** the optional GeoIP databases are not included.
  See [GeoIP / ISP databases](#geoip--isp-databases-offline) below.

### Build the image yourself

```bash
docker build -t bitmagnet-inspector:latest .
# optionally stamp a version:
docker build --build-arg VERSION=v0.10.1-inspector.1 -t bitmagnet-inspector:v0.10.1-inspector.1 .
```

---

## Quick start (prebuilt binary)

Download the binary for your platform from the
[Releases page](https://github.com/draatman/dht-webgui/releases) and verify it:

```bash
VERSION=v0.10.1-inspector.1
curl -fsSLO "https://github.com/draatman/dht-webgui/releases/download/${VERSION}/bitmagnet-inspector-linux-amd64"
curl -fsSLO "https://github.com/draatman/dht-webgui/releases/download/${VERSION}/bitmagnet-inspector_${VERSION}_checksums.txt"
sha256sum -c bitmagnet-inspector_${VERSION}_checksums.txt --ignore-missing
chmod +x bitmagnet-inspector-linux-amd64
```

Run it against a PostgreSQL instance:

```bash
export POSTGRES_HOST=127.0.0.1
export POSTGRES_PORT=5432
export POSTGRES_PASSWORD=postgres
export GEOIP_DIRECTORY=./data/geoip          # optional
./bitmagnet-inspector-linux-amd64 worker run --all
# Web UI + API: http://127.0.0.1:3333/webui
```

Available binaries: `linux-amd64`, `linux-arm64`, `darwin-amd64`, `darwin-arm64`,
`windows-amd64.exe`.

### Run individual workers

```bash
./bitmagnet-inspector-linux-amd64 worker run --keys=http_server
./bitmagnet-inspector-linux-amd64 worker run --keys=dht_crawler
./bitmagnet-inspector-linux-amd64 worker run --keys=queue_server
```

---

## Quick start (from source)

Prerequisites: **Go 1.23+**, **Node 20+ / npm**, **PostgreSQL 13+**.

```bash
git clone https://github.com/draatman/dht-webgui.git
cd dht-webgui && git checkout feat/geolite2-updates

# Build the Web UI (embedded into the Go binary)
cd webui && npm ci --no-audit --no-fund && npm run build && cd ..

# Build the binary
go build -o bitmagnet .

# Run
POSTGRES_PASSWORD=postgres ./bitmagnet worker run --all
```

Or build all release binaries at once:

```bash
./scripts/build-release.sh v0.10.1-inspector.1   # -> ./dist/
```

---

## Configuration

All settings are environment variables (uppercase, `_`-separated paths). The most
important ones:

| Variable                     | Default        | Purpose                                 |
| ---------------------------- | -------------- | --------------------------------------- |
| `POSTGRES_HOST`              | `localhost`    | PostgreSQL host                         |
| `POSTGRES_PORT`              | `5432`         | PostgreSQL port                         |
| `POSTGRES_USER`              | `postgres`     | PostgreSQL user                         |
| `POSTGRES_PASSWORD`          | `postgres`     | PostgreSQL password                     |
| `POSTGRES_DB`                | `bitmagnet`    | Database name                           |
| `HTTP_SERVER_LOCAL_ADDRESS`  | `:3333`        | Web UI + API listen address             |
| `GEOIP_DIRECTORY`            | `./data/geoip` | Where `.mmdb` files live (hot-reloaded) |
| `DHT_CRAWLER_SCALING_FACTOR` | `10`           | Crawler concurrency/buffer multiplier   |
| `TRACKER_ENABLED`            | `true`         | Enable the periodic tracker scraper     |
| `TRACKER_SCRAPE_INTERVAL`    | `60m`          | How often to scrape enabled trackers    |
| `LOG_LEVEL`                  | `info`         | `debug` / `info` / `warn` / `error`     |

Full set: `./bitmagnet-inspector-linux-amd64 config list` (or the `config` subcommands).

---

## GeoIP / ISP databases (offline)

The app never calls a GeoIP web service. It reads `.mmdb` files from
`GEOIP_DIRECTORY` (default `./data/geoip`):

| File                                               | Provides                                              |
| -------------------------------------------------- | ----------------------------------------------------- |
| `GeoLite2-City.mmdb` / `dbip-city-lite.mmdb`       | country, city, lat/lon, timezone                      |
| `GeoLite2-ASN.mmdb` / `dbip-asn-lite.mmdb`         | ASN number + ISP / organisation                       |
| `GeoLite2-Country.mmdb` / `dbip-country-lite.mmdb` | country fallback when City does not resolve a country |

- **Hot-reload:** dropping a file into the directory reloads it within a few seconds —
  no restart. Replace existing files atomically (write a temporary file and
  rename it), rather than overwriting an open database in place. If a
  replacement cannot be opened, the app keeps the previous database in memory
  and reports the error in GeoIP status. Removing a database file unloads it.
- **Web upload:** the **Trackers & GeoIP** tab lets you select an MMDB or
  GeoLite2 ZIP separately for City, ASN and Country. A ZIP must contain exactly
  one matching GeoLite2 MMDB for that role. The app streams that file without
  extracting archive paths, checks the MMDB type, and replaces the old file
  only after validation. ZIP uploads support stored or deflate compression
  only; the ZIPs on `feat/geoip-live-connections` use LZMA and must first be
  extracted locally using an LZMA-capable tool such as 7-Zip, then uploaded as
  MMDB files. The maximum upload and expanded MMDB size is 512 MB.
- The app writes validated uploads to its configured `GEOIP_DIRECTORY`
  (`/data/geoip` in Compose) with mode `0644`; it must have write access to
  that directory. The updater uses the same mounted directory. If running
  either container under a custom UID, grant that UID directory access without
  making the directory world-writable or recursively changing permissions.
- **Never committed / never in the image:** `.mmdb` files are git-ignored and mounted
  via the `./data/geoip` volume.

### Automatic MaxMind updates

The optional MaxMind `geoipupdate` container downloads GeoLite2 City, ASN and Country.
Lookups remain offline; only the updater contacts MaxMind. Create a free
[MaxMind account](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data/),
accept the license, and obtain your account ID and license key. On the host, create
a private `.env` in the project directory (do not put credentials in Git):

```text
GEOIPUPDATE_ACCOUNT_ID=your_account_id
GEOIPUPDATE_LICENSE_KEY=your_license_key
```

Restrict access to the file, e.g. `chmod 600 .env` on Linux. `.env` is ignored
by Git and excluded from the Docker build context. Environment variables and
container configuration can be read by Docker administrators; do not share
`docker compose config` output containing secrets.

Run the app and optional updater together:

```bash
docker compose -f docker-compose.prod.yml -f docker-compose.geoip.yml up -d --build
docker compose -f docker-compose.prod.yml -f docker-compose.geoip.yml ps
docker compose -f docker-compose.prod.yml -f docker-compose.geoip.yml logs --tail=100 geoipupdate
```

The updater checks every 24 hours, writes each download to a temporary file,
checks its checksum, then replaces that database atomically. Failed downloads
leave the existing file intact; check logs and container health and fix failures
promptly. City and ASN update independently. The app watches the shared
directory and reloads changed databases within a few seconds. Check readiness
and build dates in **Trackers & GeoIP** or `/api/geoip/status`. If Country is
missing, download GeoLite2 Country from your MaxMind account and upload its
ZIP/MMDB, or enable the updater. City can still provide country information.
The updater
requires outbound DNS and HTTPS for downloads, including redirects to MaxMind's
download hosts; the application does not send IP lookups to MaxMind. No MaxMind
credentials are needed if updating manually.

Follow the current [GeoLite EULA](https://www.maxmind.com/en/geolite2/eula):
provide attribution, promptly use updated databases, and stop using and destroy
old copies within 30 days after release of a replacement. This includes copies
in backups: manage and remove them as required. If updates fail, retaining an old
database for recovery does not override this obligation; remove it from the
live directory and backups before the deadline if it cannot be updated. Check
the current agreement for sharing, termination, and other terms. This product
includes GeoLite Data created by MaxMind, available from
[https://www.maxmind.com](https://www.maxmind.com).

Alternatively, manually obtain compatible databases from
[MaxMind](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data/) or
[DB-IP](https://db-ip.com/db/download/ip-to-city-lite) and follow their terms.
The `feat/geoip-live-connections` branch currently contains City, ASN and
Country ZIP archives. They are not bundled into this branch or installed
automatically. MaxMind requires distributors to impose substantially similar
license obligations on recipients, including deletion of old versions; a
public repository and its history may not enforce those obligations. The
repository owner should review redistribution terms and remove the archives
and accessible historical copies if needed. Prefer account-based downloads.

---

## Ports

| Port | Proto   | Purpose                                   |
| ---- | ------- | ----------------------------------------- |
| 3333 | TCP     | Web UI (`/webui`) + REST/SSE API (`/api`) |
| 3334 | TCP/UDP | BitTorrent peer port                      |
| 6881 | TCP/UDP | DHT (BEP 5)                               |

For the crawler to discover many peers, allow inbound UDP on 3334 and 6881 (the crawler
also works outbound-only, with reduced reach).

---

## What you get (Web UI tabs)

1. **Map & Connections** — live dark world map with pulsing pins + animated arcs,
   colour-coded DHT/tracker/BEP-9 events, country/heat toggle, top IPs, a resizable live
   connection ticker, and a **Honeypot IP Inspector** (ports, rDNS, node/peer ID, geo,
   ASN/ISP, 1m/1h/24h + total hits, first/last seen, linked torrents).
2. **Search & Filters** — Tixati-style torrent search with regex/include/exclude,
   size/file/source filters, a file-tree inspector with per-tracker scrape stats, and
   saved filter **Channels**.
3. **Live Log** — full-screen real-time log/packet stream with pause/resume, filters,
   crawl-proof metrics (routing size, pkt/s, infohashes/min, metadata rate) and NDJSON export.
4. **Trackers & GeoIP** — add/import UDP (BEP 15) + HTTP/HTTPS (BEP 3/48) trackers, scrape
   peers, and upload/reload `.mmdb` files.

---

## Health check

```bash
curl -fsS http://127.0.0.1:3333/api/stats | jq .
```

The container ships a `HEALTHCHECK` that probes `/api/stats`.

Useful verification commands:

```bash
docker compose -f docker-compose.prod.yml ps
docker compose -f docker-compose.prod.yml logs --tail=200 postgres
docker compose -f docker-compose.prod.yml logs --tail=200 bitmagnet
curl -fsS http://127.0.0.1:3333/api/stats
curl -fsSL -o /dev/null -w "%{http_code}\n" http://127.0.0.1:3333/webui/
```

The web UI should return HTTP 200 after following redirects, and `/api/stats`
should return JSON. A missing Compose v2 plugin is a host prerequisite.

Before starting a source build, run:

```bash
go test ./...
cd webui
npm ci --no-audit --no-fund
npm run lint
npm test
npm run build
cd ..
go build ./...
```

For ChromeHeadless under Linux, run Angular tests as a non-root user. Do not
disable Chrome's sandbox by default.

---

## Upgrading

```bash
git pull --ff-only
docker compose -f docker-compose.prod.yml up -d --build
```

Database migrations run automatically on start (goose). Your Postgres volume and GeoIP
files are preserved.

---

## API reference (short)

| Method                | Path                                 | Purpose                                                             |
| --------------------- | ------------------------------------ | ------------------------------------------------------------------- |
| GET                   | `/api/stats`                         | Crawl metrics (routing size, pkt/s, infohashes/min, metadata rate)  |
| GET                   | `/api/events/stream`                 | SSE stream of live connections (geo-enriched)                       |
| GET                   | `/api/logs/stream`                   | SSE stream of logs / packet events                                  |
| GET                   | `/api/connections`                   | Recent connections (`?limit`, `?ip`, `?infoHash`, `?event`)         |
| GET                   | `/api/ips/top`                       | Top IPs by hit count                                                |
| GET                   | `/api/ips/:ip`                       | Honeypot IP inspector payload                                       |
| GET                   | `/api/geoip/status`                  | Loaded `.mmdb` files + cache stats                                  |
| POST                  | `/api/geoip/reload`                  | Force reload of GeoIP databases                                     |
| POST                  | `/api/geoip/upload`                  | Multipart upload (`role`, `file`) — hot-reloads                     |
| GET                   | `/api/torrents`                      | Search (`q`, `regex`, `include`, `exclude`, `minSize`, `source`, …) |
| GET                   | `/api/torrents/:hash` / `/files`     | Torrent detail + file list + per-tracker scrapes                    |
| GET/POST/PATCH/DELETE | `/api/trackers`                      | CRUD trackers                                                       |
| POST                  | `/api/trackers/scrape/:hash`         | Scrape all enabled trackers for a torrent                           |
| POST                  | `/api/trackers/peers/:hash`          | Announce to trackers, stream peers into the map                     |
| POST                  | `/api/trackers/import-from-torrents` | Import trackers from saved `.torrent` files                         |
