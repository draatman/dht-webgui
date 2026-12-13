# ERRORS — bitmagnet-extended

Running log of errors, root causes, and fixes. Newest first.

---

## `panic: already closed` on DHT shutdown — RESOLVED
**Symptom:** Server panicked `panic: already closed` in `github.com/anacrolix/torrent.(*Torrent).Drop` at `internal/dht/metadata.go` when the process shut down or context was cancelled mid-fetch.
**Root cause:** `defer t.Drop()` ran after the torrent's `GotInfo` handling / client close had already dropped the handle, so `Drop()` was called on an already-closed torrent.
**Fix:** Removed the unconditional `defer t.Drop()` in `fetchMetadata()`. Let `GotInfo`/context termination manage lifetime; the peer client is closed wholesale by `Stop()`.
**File:** `internal/dht/metadata.go`
**Verified:** 500+ seconds stable uptime, 0 panics after fix.

---

## Build break: undefined `ListLocalNodes`, `GetRecentMetadataJob`, `Store.GetDownloads(ctx)` — RESOLVED
**Symptom:** `go build` failed: `s.cfg.DB.ListLocalNodes undefined`, `s.cfg.DB.GetRecentMetadataJob undefined`, `Store.GetDownloads(ctx)` wrong signature, plus a `map[string]interface{}` composite-literal newline syntax error.
**Root cause:** Half-written API handlers referenced DB/storage methods that were never implemented; one composite literal lacked a trailing comma.
**Fix:**
- `internal/database/peers.go`: added `ListDHTNodes(limit int)` and `CountBySource()`.
- `internal/storage/storage.go`: added `DownloadInfo` + `GetDownloads() ([]DownloadInfo,error)`.
- `internal/api/torrents.go`: rewrote `getDHTNeighbors`, `getDownloads`, `getMetadataJobStatus`; added `getPeerSources`; removed `getActiveCrawlerTask`.
- `internal/api/handler.go`: registered the new routes.
**Verified:** `go build -o /tmp/bmtest .` exits 0.

---

## Legacy peers foreign key rejected DHT-only peers — RESOLVED
**Symptom:** `save peer <ip>: constraint failed: FOREIGN KEY constraint failed (787)`.
**Root cause:** Old `peers` table had `FOREIGN KEY(info_hash) REFERENCES torrents(info_hash)`; DHT routing nodes have no infohash.
**Fix:** `internal/database/migration.go` `migrateLegacyPeers()` rebuilds the table without the FK when detected.
**Verified:** 0 constraint errors in later runs; `TestMigrateLegacyPeerForeignKey` passes.

---

## SQLite C driver link conflict — RESOLVED
**Symptom:** `multiple definition of sqlite3_*` at link time (mattn/go-sqlite3 vs anacrolix embedded sqlite).
**Root cause:** Two C SQLite libraries linked into one binary.
**Fix:** Switched to pure-Go `modernc.org/sqlite` driver.
**Verified:** Clean `CGO_ENABLED=0` static build.

