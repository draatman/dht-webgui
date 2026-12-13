# bitmagnet

> **bitmagnet inspector** (fork) — this branch adds an active DHT crawler dashboard, a
> UDP+HTTP tracker scraper, offline GeoIP/ISP lookups and a dark 4-tab Web UI on top of
> upstream bitmagnet. See **[docs/INSTALL.md](docs/INSTALL.md)** to install/run and
> **[RELEASE.md](RELEASE.md)** for the latest release. Quick start:
> `docker compose -f docker-compose.prod.yml up -d --build` from a repository
> checkout → http://localhost:3333/webui

A self-hosted BitTorrent indexer, DHT crawler, content classifier and torrent search engine with web UI, GraphQL API and Servarr stack integration.

Visit the website at [bitmagnet.io](https://bitmagnet.io).

## Verify a source checkout

```bash
go test ./...
cd webui && npm ci --no-audit --no-fund && npm run lint && npm test
npm run build
cd .. && go build ./...
```

Run the Angular tests as a non-root user in Linux containers. If Chrome is running
as root, use a dedicated non-root account rather than disabling Chrome's sandbox.

## Docker deployment

Docker Engine and the Docker Compose v2 plugin are required:

```bash
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml ps
curl -fsS http://127.0.0.1:3333/api/stats
```

Open `http://127.0.0.1:3333/webui`. See [docs/INSTALL.md](docs/INSTALL.md) for
configuration, storage, PostgreSQL, GeoIP, and troubleshooting details.
