# Install & Run — bitmagnet inspector

A single binary / container that runs an **active DHT crawler**, a **UDP+HTTP tracker
scraper**, an **offline GeoIP/ASN lookup**, a **REST + SSE API** and a **dark 4-tab Web UI**
(live T-Pot-style world map, torrent search, live log, tracker/GeoIP manager).

It needs one external dependency: **PostgreSQL** (13+). Everything else is embedded.

---

## Quick start (Docker) — recommended

Requires Docker 20.10+ with Compose v2.

```bash
# 1. Get the compose file + a data directory
mkdir -p bitmagnet-inspector/data/geoip
cd bitmagnet-inspector
curl -fsSL -o docker-compose.prod.yml \
  https://raw.githubusercontent.com/draatman/dht-webgui/main/docker-compose.prod.yml

# 2. (Optional but recommended) drop GeoIP databases in data/geoip/
#    GeoLite2-City.mmdb, GeoLite2-ASN.mmdb   (or dbip-city-lite.mmdb / dbip-asn-lite.mmdb)
#    They are hot-reloaded; you can also upload them later in the Web UI.

# 3. Start
docker compose -f docker-compose.prod.yml up -d

# 4. Open the UI
#    http://localhost:3333/webui
```

The image is published to GitHub Container Registry on every tagged release:

```bash
docker pull ghcr.io/draatman/dht-webgui:latest
```

To use the published image instead of building locally, replace `build: .` with
`image: ghcr.io/draatman/dht-webgui:latest` in `docker-compose.prod.yml`.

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
cd dht-webgui && git checkout feat/geoip-live-connections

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

| Variable | Default | Purpose |
|---|---|---|
| `POSTGRES_HOST` | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_USER` | `postgres` | PostgreSQL user |
| `POSTGRES_PASSWORD` | `postgres` | PostgreSQL password |
| `POSTGRES_DB` | `bitmagnet` | Database name |
| `HTTP_SERVER_LOCAL_ADDRESS` | `:3333` | Web UI + API listen address |
| `GEOIP_DIRECTORY` | `./data/geoip` | Where `.mmdb` files live (hot-reloaded) |
| `DHT_CRAWLER_SCALING_FACTOR` | `10` | Crawler concurrency/buffer multiplier |
| `TRACKER_ENABLED` | `true` | Enable the periodic tracker scraper |
| `TRACKER_SCRAPE_INTERVAL` | `60m` | How often to scrape enabled trackers |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |

Full set: `./bitmagnet-inspector-linux-amd64 config list` (or the `config` subcommands).

---

## GeoIP / ISP databases (offline)

The app never calls a GeoIP web service. It reads `.mmdb` files from
`GEOIP_DIRECTORY` (default `./data/geoip`):

| File | Provides |
|---|---|
| `GeoLite2-City.mmdb` / `dbip-city-lite.mmdb` | country, city, lat/lon, timezone |
| `GeoLite2-ASN.mmdb` / `dbip-asn-lite.mmdb` | ASN number + ISP / organisation |

- **Hot-reload:** dropping a file into the directory reloads it within a few seconds —
  no restart.
- **Web upload:** the **Trackers & GeoIP** tab has an uploader for each role.
- **Never committed / never in the image:** `.mmdb` files are git-ignored and mounted
  via the `./data/geoip` volume.

Download links and licensing notes: [`data/geoip/README.md`](../data/geoip/README.md).

---

## Ports

| Port | Proto | Purpose |
|---|---|---|
| 3333 | TCP | Web UI (`/webui`) + REST/SSE API (`/api`) |
| 3334 | TCP/UDP | BitTorrent peer port |
| 6881 | TCP/UDP | DHT (BEP 5) |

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
curl -fsSI http://127.0.0.1:3333/webui
```

The web UI should return HTTP 200 at `/webui`, and `/api/stats` should return
JSON. A missing Compose v2 plugin is a host prerequisite; install Docker Compose
or use the Docker CLI equivalents if Compose is unavailable.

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
docker compose -f docker-compose.prod.yml pull
docker compose -f docker-compose.prod.yml up -d
```

Database migrations run automatically on start (goose). Your Postgres volume and GeoIP
files are preserved.

---

## API reference (short)

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/stats` | Crawl metrics (routing size, pkt/s, infohashes/min, metadata rate) |
| GET | `/api/events/stream` | SSE stream of live connections (geo-enriched) |
| GET | `/api/logs/stream` | SSE stream of logs / packet events |
| GET | `/api/connections` | Recent connections (`?limit`, `?ip`, `?infoHash`, `?event`) |
| GET | `/api/ips/top` | Top IPs by hit count |
| GET | `/api/ips/:ip` | Honeypot IP inspector payload |
| GET | `/api/geoip/status` | Loaded `.mmdb` files + cache stats |
| POST | `/api/geoip/reload` | Force reload of GeoIP databases |
| POST | `/api/geoip/upload` | Multipart upload (`role`, `file`) — hot-reloads |
| GET | `/api/torrents` | Search (`q`, `regex`, `include`, `exclude`, `minSize`, `source`, …) |
| GET | `/api/torrents/:hash` / `/files` | Torrent detail + file list + per-tracker scrapes |
| GET/POST/PATCH/DELETE | `/api/trackers` | CRUD trackers |
| POST | `/api/trackers/scrape/:hash` | Scrape all enabled trackers for a torrent |
| POST | `/api/trackers/peers/:hash` | Announce to trackers, stream peers into the map |
| POST | `/api/trackers/import-from-torrents` | Import trackers from saved `.torrent` files |
