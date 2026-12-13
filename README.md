# bitmagnet-extended (beta)

A single-binary DHT metadata indexer and local Web GUI based on the bitmagnet/anacrolix crawler stack. It discovers real infohashes, resolves peers, fetches and verifies metadata, stores it locally, and displays crawler activity and peer/client connections.

## Features

- BEP-51 infohash sampling and BEP-5 `get_peers` traversal with bootstrap refresh.
- IPv4 and IPv6 DHT UDP listeners and BitTorrent TCP listeners on port 6881.
- Shared DHT rate limit and bounded metadata workers/peer connections.
- Real BEP-9 metadata downloads; SHA-1 infohash verification before persistence.
- Cache-aside API: local SQLite/file storage first, online DHT/peer fallback second.
- SQLite WAL database and atomic `.torrent` writes across five shards.
- Search, file trees, metadata downloads, live counters, and Server-Sent Events.
- MapLibre GL + deck.gl map with local MaxMind City/ASN enrichment.
- Periodic HTTP/HTTPS open-tracker scraping.
- Loopback-only Web UI by default (`127.0.0.1:8080`). No account or API token is required.

The crawler indexes metadata only; it does not request torrent content pieces.

## Build and run

Requirements: Go 1.23.6 or newer and network access to the public DHT.

```bash
git clone --branch beta https://github.com/draatman/dht-webgui.git bitmagnet-extended
cd bitmagnet-extended
go build -o bitmagnet-extended .
./bitmagnet-extended -config config.yaml
```

Open <http://127.0.0.1:8080>. For best crawler connectivity, allow inbound/outbound UDP and TCP port 6881 on IPv4 and IPv6. Outbound-only operation still works, but incoming discovery is reduced.

Data is created under `data/`:

```text
data/torrents.db                 SQLite WAL index
data/torrents/0 ... /4           Sharded verified .torrent files
```

Back up `data/torrents.db*` before upgrading. Migrations run automatically at startup. Runtime data, binaries, and logs are not committed to git.

## GeoIP / ASN setup

GeoIP is optional for crawling but required for map coordinates and ISP/ASN labels. With a MaxMind account and GeoLite2 license, download these databases and place them at:

```text
geoip/GeoLite2-City.mmdb
geoip/GeoLite2-ASN.mmdb
```

The paths are configurable in `config.yaml`. Missing databases produce a startup warning, not a crash; peers continue to be indexed and remain visible in the connections list. Database files are intentionally not bundled.

## Configuration

See `config.yaml` for all defaults:

- `dht.rate_limit`: shared outbound DHT query limit per second.
- `dht.max_peer_conns`: BitTorrent peer connection limits.
- `dht.metadata_workers`: concurrent metadata jobs.
- `dht.metadata_timeout_seconds`: peer discovery plus metadata timeout.
- `tracker.interval_minutes`: HTTP/HTTPS scrape interval.
- `webui.listen_addr`: keep `127.0.0.1` unless access control and TLS are added externally.

## API

| Endpoint | Purpose |
| --- | --- |
| `GET /api/healthz` | Health check |
| `GET /api/torrents?q=&limit=&offset=` | Search indexed hashes and names |
| `GET /api/torrents/:infohash` | Metadata/details with online fallback |
| `GET /api/torrents/:infohash/download` | Verified `.torrent` download |
| `GET /api/stats` | Live routing, QPS, hashes/min, metadata and peer counters |
| `GET /api/peers` | All observed DHT nodes, clients, and BitTorrent peers |
| `GET /api/peers/map` | Peers with nonzero GeoIP coordinates |
| `GET /api/scrapes` | Latest tracker scrape results |
| `GET /live-log` | Persistent SSE crawler/metadata/tracker stream |

Metadata fetches can fail when no reachable peer has the requested metadata. `metadata_attempts` and `metadata_failures` expose this normally expected network behavior.

## Verification

```bash
go test ./...
go test -race ./...
go vet ./...
go build -o bitmagnet-extended .
```

See [DEVELOPMENT_LOG.md](DEVELOPMENT_LOG.md) for implementation history, live-network proof, resume instructions, and current verification state. Update that file with every subsequent implementation or verification milestone.

## Current protocol limits

- Online metadata fetching currently supports 40-character BitTorrent v1 infohashes through anacrolix. BEP-52 v2/hybrid online fetching is **not yet implemented or claimed as verified**.
- Tracker scraping supports HTTP/HTTPS announce URLs, not UDP trackers.
- Map tiles and browser libraries are loaded from public CDNs; serve them locally for a fully offline UI.
- This beta is not the complete upstream bitmagnet application and does not include its classifier, GraphQL API, or PostgreSQL backend.
