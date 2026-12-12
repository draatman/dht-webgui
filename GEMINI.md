# Project: DHT WebGUI Indexer & Live Connection Map

## Environment & Role
- Target OS: Ubuntu Server. Act as lead developer: write code, compile, run tests, inspect errors, and fix bugs yourself.
- Backend: Go (single binary) with SQLite (WAL mode) + sharded `.torrent` storage under `./data/torrents/`.
- Frontend: Dark Web UI (similar to bitmagnet/dhtc) with search, file-tree viewer, `.torrent` download, and a MapLibre GL JS + deck.gl world map showing live connections (IP, Country, ISP/ASN).

## Core Requirements
1. **Cache-Aside (Local-First + Online Fallback):** Check local SQLite and `./data/torrents/` first; if missing, fetch metadata online via DHT/peers (`ut_metadata` / BEP 9) and save locally.
2. **Protocol & Network:** Dual-stack IPv4 (`0.0.0.0`) + IPv6 (`::`) on port 6881 (TCP/UDP), BitTorrent v1 + v2/hybrid (BEP 52) support, and periodic open-tracker scraping.
3. **GeoIP/ASN:** Use local MaxMind `.mmdb` databases (`GeoLite2-City.mmdb`, `GeoLite2-ASN.mmdb`) for instant IP-to-ISP/Country resolution.
4. **Safety:** Bind the Web UI HTTP server to `127.0.0.1:8080` by default and enforce rate/connection limits on DHT and peer sockets.
