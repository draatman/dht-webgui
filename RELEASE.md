# Release — v0.10.1-inspector.1

First release of the **bitmagnet inspector** fork: the upstream bitmagnet engine extended
with an active-tracking pipeline, offline GeoIP and a dark 4-tab Web UI.

Base: `bitmagnet-io/bitmagnet` @ `v0.10.1-beta.1`. Branch: `feat/geoip-live-connections`.

## Highlights

- **Active DHT crawler** (BEP 5 / BEP 9) with live proof metrics.
- **Tracker manager & scraper**: UDP (BEP 15) + HTTP/HTTPS (BEP 3/48) scrape/announce,
  add/edit/import tracker URLs, peer queries for non-DHT torrents.
- **Offline GeoIP/ISP** from `./data/geoip/*.mmdb` (City + ASN), with **hot-reload** and a
  Web UI uploader.
- **Dark 4-tab Web UI**: Map & Connections (live T-Pot-style map + Honeypot IP Inspector),
  Search & Filters (with saved Channels), Live Log, Trackers & GeoIP.
- **REST + SSE API** (`/api/*`) and a multi-stage **Docker** image.

## Artefacts

| Artefact                                                | Description                           |
| ------------------------------------------------------- | ------------------------------------- |
| `bitmagnet-inspector-linux-amd64`                       | Static Linux x86-64 binary            |
| `bitmagnet-inspector-linux-arm64`                       | Static Linux ARM64 binary             |
| `bitmagnet-inspector-darwin-amd64`                      | macOS Intel binary                    |
| `bitmagnet-inspector-darwin-arm64`                      | macOS Apple Silicon binary            |
| `bitmagnet-inspector-windows-amd64.exe`                 | Windows x86-64 binary                 |
| `bitmagnet-inspector_v0.10.1-inspector.1_checksums.txt` | SHA-256 checksums                     |
| `ghcr.io/draatman/dht-webgui:<tag>`                     | Multi-arch Docker image (built by CI) |

Each binary embeds the Web UI — no separate assets to copy. Only **PostgreSQL** is required.

## Install / run

See **[docs/INSTALL.md](docs/INSTALL.md)** for full instructions (Docker, binaries, from
source, configuration, GeoIP, ports, API).

Quick start:

```bash
docker compose -f docker-compose.prod.yml up -d   # UI at http://localhost:3333/webui
```

## Verification performed for this release

- `go build ./...` clean; unit tests for `internal/geoip` and `internal/tracker` pass.
- Angular production build clean (1.78 MB) and embedded into the binary.
- All five cross-compiled binaries validated (`file`: static ELF, PE32+, Mach-O arm64).
- The Linux release binary was run against a real PostgreSQL 16.2 and served
  `/api/stats` (200), `/webui/` (200) and the embedded `assets/map/world-110m.json` (107 KB).
- Live crawl verified earlier: DHT routing table populated, ~21 UDP pkt/s, real BEP-9
  metadata fetches, real torrents persisted, tracker scrape (BEP 15) reaching all UDP trackers.

## Docker image

The image is built and pushed by `.github/workflows/release.yml` on every `v*` tag
(runs in GitHub Actions where Docker is available; this build environment has no container
runtime). Build locally with `docker build --build-arg VERSION=v0.10.1-inspector.1 -t bitmagnet-inspector .`.
