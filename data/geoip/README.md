# GeoIP Databases (`./data/geoip/`)

Place offline MaxMind / DB-IP `.mmdb` files here. The app hot-loads these at startup and (planned) via the Web UI uploader.

## Supported files

| Purpose | Accepted filenames | Provides |
| --- | --- | --- |
| City / Country | `GeoLite2-City.mmdb` or `dbip-city-lite.mmdb` | country, city, lat/lon, timezone |
| ASN / ISP | `GeoLite2-ASN.mmdb` or `dbip-asn-lite.mmdb` | ASN number, ISP / org name |

## Where to get them

- **MaxMind GeoLite2** (free, requires account + license key):
  https://dev.maxmind.com/geoip/geolite2-free-geolocation-data
  Download `GeoLite2-City.tar.gz` and `GeoLite2-ASN.tar.gz`, extract the `.mmdb` files here.
- **DB-IP Lite** (free, no key): https://db-ip.com/db/download/ip-to-city-lite and ip-to-asn-lite (MMDB format).

## Configure paths

Edit `config.yaml`:
```yaml
geoip:
  city_db: data/geoip/GeoLite2-City.mmdb
  asn: data/geoip/GeoLite2-ASN.mmdb
```

The application tolerates missing files (logs a warning). Peers are still recorded; only map coordinates / ISP labels are absent until a DB is present.

> These `.mmdb` files are large and license-restricted and are **excluded from git** (see `.gitignore`). Upload them to the server manually or via the Web UI uploader.
