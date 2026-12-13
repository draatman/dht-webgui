# bitmagnet

> **bitmagnet inspector** (fork) — this branch adds an active DHT crawler dashboard, a
> UDP+HTTP tracker scraper, offline GeoIP/ISP lookups (City, Country, ASN) and a dark
> 4-tab Web UI on top of upstream bitmagnet. See **[docs/INSTALL.md](docs/INSTALL.md)**
> to install/run and **[RELEASE.md](RELEASE.md)** for the latest release. Quick start:
> `docker compose -f docker-compose.prod.yml up -d --build` from a repository
> checkout → http://localhost:3333/webui

A self-hosted BitTorrent indexer, DHT crawler, content classifier and torrent search engine with web UI, GraphQL API and Servarr stack integration.

Visit the website at [bitmagnet.io](https://bitmagnet.io).

## Install on your PC

Follow the [step-by-step install guide](docs/INSTALL.md#install-on-your-pc-docker--recommended)
for Windows, macOS or Linux. It covers Docker setup, starting the app, checking
that it works, and troubleshooting.

### Ubuntu: install Docker Compose

If `docker compose` reports `unknown shorthand flag: 'f' in -f`, the Compose
plugin may be missing. On Ubuntu 24.04 with the Ubuntu `docker.io` package:

```bash
sudo apt update
sudo apt install docker-compose-v2
docker compose version
```

Then, from the project directory, start the app:

```bash
sudo docker compose -f docker-compose.prod.yml up -d --build
```

Open [http://localhost:3333/webui/](http://localhost:3333/webui/). If the
package cannot be found, check your Ubuntu version with `cat /etc/os-release`.
If pasted commands include characters such as `^[[200~`, remove them before
running the command.

If the image build fails with `Missing: @angular/core@17.2.0 from lock file`,
see the [older checkout build fix](docs/INSTALL.md#troubleshooting).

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
cp .env.example .env          # set a strong POSTGRES_PASSWORD
./scripts/extract-geolite.sh  # extract bundled GeoIP databases
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml ps
curl -fsS http://127.0.0.1:3333/api/stats
```

The web UI is bound to `127.0.0.1:3333` by default (SSH-tunnel access). For
remote access, use `ssh -L 3333:127.0.0.1:3333 user@host`. See
[docs/INSTALL.md](docs/INSTALL.md) for configuration, storage, PostgreSQL,
GeoIP, SSH-tunnel setup, and troubleshooting details.

### Attribution

This product includes GeoLite2 data created by MaxMind, available from
[https://www.maxmind.com](https://www.maxmind.com). Licensed under CC BY-SA 4.0.
