package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// listTorrents implements the Search & Filters tab query API.
func (h *handlers) listTorrents(c *gin.Context) {
	offset, err := parseNonNegative(c.Query("offset"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
		return
	}

	db, err := h.db.Get()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	limit := intQuery(c, "limit", 50)
	if limit > 500 {
		limit = 500
	}

	where, args := torrentFilters(c)
	whereClause := strings.Join(where, " and ")

	orderColumn, orderDirection := torrentOrder(c)

	type row struct {
		InfoHash   []byte
		Name       string
		Size       int64
		FilesCount *int
		CreatedAt  time.Time
		Seeders    *int
		Leechers   *int
		Extension  *string
		HasDHT     bool
		HasTracker bool
	}

	query := `
select t.info_hash, t.name, t.size, t.files_count, t.created_at, t.extension,
       max(s.seeders) as seeders, max(s.leechers) as leechers,
       bool_or(s.source = 'dht') as has_dht,
       bool_or(s.source is not null and s.source <> 'dht') as has_tracker
from torrents t
left join torrents_torrent_sources s on s.info_hash = t.info_hash
where ` + whereClause + `
group by t.info_hash
order by ` + orderColumn + ` ` + orderDirection + ` nulls last
limit ? offset ?`

	pageArgs := append(append([]any{}, args...), limit, offset)

	var rows []row
	if err := db.Raw(query, pageArgs...).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	if err := db.Raw(`select count(*) from torrents t where `+whereClause, args...).Scan(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not count torrents"})
		h.logger.Errorf("counting torrents: %v", err)
		return
	}

	out := make([]torrentRow, 0, len(rows))
	for _, r := range rows {
		infoHash := hexEncode(r.InfoHash)

		src := "dht"
		if r.HasDHT && r.HasTracker {
			src = "both"
		} else if r.HasTracker {
			src = "tracker"
		}

		tr := torrentRow{
			InfoHash:  infoHash,
			Name:      r.Name,
			Size:      uint64(r.Size),
			CreatedAt: r.CreatedAt.UnixMilli(),
			Seeders:   intValue(r.Seeders),
			Leechers:  intValue(r.Leechers),
			Source:    src,
			Magnet:    magnetLink(infoHash, r.Name),
		}

		if r.FilesCount != nil {
			tr.FilesCount = *r.FilesCount
		}

		if r.Extension != nil {
			tr.Extension = *r.Extension
		}

		out = append(out, tr)
	}

	c.JSON(http.StatusOK, gin.H{
		"torrents": out,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// getTorrent returns a single torrent with per-tracker scrape stats.
func (h *handlers) getTorrent(c *gin.Context) {
	db, err := h.db.Get()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	infoHash := strings.ToLower(strings.TrimSpace(c.Param("infoHash")))

	raw, err := decodeHex(infoHash)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	type row struct {
		InfoHash    []byte
		Name        string
		Size        int64
		Private     bool
		FilesCount  *int
		CreatedAt   time.Time
		PieceLength *int64
	}

	var r row
	if err := db.Raw(`select info_hash, name, size, private, files_count, created_at, piece_length
from torrents where info_hash = ?`, raw).Scan(&r).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if r.Name == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "torrent not found"})
		return
	}

	payload := gin.H{
		"infoHash":  infoHash,
		"name":      r.Name,
		"size":      uint64(r.Size),
		"private":   r.Private,
		"createdAt": r.CreatedAt.UnixMilli(),
		"firstSeen": r.CreatedAt.UnixMilli(),
		"magnet":    magnetLink(infoHash, r.Name),
	}

	type popularityRow struct {
		LastSeen *time.Time
		Seeders  *int
		Leechers *int
		Sources  int
	}
	var popularity popularityRow
	if err := db.Raw(`
select max(s.updated_at) as last_seen,
       max(s.seeders) as seeders,
       max(s.leechers) as leechers,
       count(*) as sources
from torrents_torrent_sources s
where s.info_hash = ?`, raw).Scan(&popularity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load torrent popularity"})
		h.logger.Errorf("loading torrent popularity: %v", err)
		return
	}
	if popularity.LastSeen != nil {
		payload["lastSeen"] = popularity.LastSeen.UnixMilli()
	}
	payload["seeders"] = intValue(popularity.Seeders)
	payload["leechers"] = intValue(popularity.Leechers)
	payload["sources"] = popularity.Sources

	if r.FilesCount != nil {
		payload["filesCount"] = *r.FilesCount
	}

	if r.PieceLength != nil {
		payload["pieceLength"] = *r.PieceLength
	}

	if h.trackers != nil {
		if scrapes, sErr := h.trackers.TorrentTrackers(infoHash); sErr == nil {
			payload["trackers"] = scrapes
		}
	}

	c.JSON(http.StatusOK, payload)
}

// getTorrentFiles returns file rows for the file inspector tree.
func (h *handlers) getTorrentFiles(c *gin.Context) {
	db, err := h.db.Get()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	infoHash := strings.ToLower(strings.TrimSpace(c.Param("infoHash")))

	raw, err := decodeHex(infoHash)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	type row struct {
		Path      string
		Size      int64
		Extension *string
	}

	var rows []row
	if err := db.Raw(`select path, size, extension from torrent_files where info_hash = ? order by path`, raw).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	files := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		f := gin.H{"path": r.Path, "size": uint64(r.Size)}

		if r.Extension != nil {
			f["extension"] = *r.Extension
		}

		files = append(files, f)
	}

	c.JSON(http.StatusOK, gin.H{"infoHash": infoHash, "files": files, "count": len(files)})
}

func parseNonNegative(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}

	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, errInvalidInfohash
		}
	}

	return strconv.Atoi(raw)
}
