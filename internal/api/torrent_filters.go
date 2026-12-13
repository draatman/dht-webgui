package api

import (
	"encoding/hex"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type torrentRow struct {
	InfoHash   string `json:"infoHash"`
	Name       string `json:"name"`
	Size       uint64 `json:"size"`
	FilesCount int    `json:"filesCount"`
	CreatedAt  int64  `json:"createdAt"`
	Seeders    int    `json:"seeders"`
	Leechers   int    `json:"leechers"`
	Source     string `json:"source"`
	Extension  string `json:"extension,omitempty"`
	Magnet     string `json:"magnet"`
}

func hexEncode(b []byte) string { return hex.EncodeToString(b) }

func decodeHex(s string) ([]byte, error) {
	raw, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(s)))
	if err != nil {
		return nil, err
	}

	if len(raw) != 20 {
		return nil, errInvalidInfohash
	}

	return raw, nil
}

type apiError string

func (e apiError) Error() string { return string(e) }

const errInvalidInfohash = apiError("infohash must be 20 bytes (40 hex chars)")

func intValue(v *int) int {
	if v == nil {
		return 0
	}

	return *v
}

func splitList(v string) []string {
	parts := strings.FieldsFunc(v, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\t'
	})

	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}

	return out
}

func magnetLink(infoHash, name string) string {
	return "magnet:?xt=urn:btih:" + infoHash + "&dn=" + url.QueryEscape(name)
}

// torrentFilters builds the WHERE clause shared by list and count queries.
func torrentFilters(c *gin.Context) ([]string, []any) {
	where := []string{"1 = 1"}

	var args []any

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		where = append(where, "(t.name ilike ? or encode(t.info_hash, 'hex') ilike ? or exists (select 1 from torrent_files f where f.info_hash = t.info_hash and f.path ilike ?) or exists (select 1 from tracker_scrapes ts join trackers tr on tr.id = ts.tracker_id where ts.info_hash = t.info_hash and (tr.url ilike ? or tr.label ilike ?)))")
		args = append(args, "%"+q+"%", "%"+q+"%", "%"+q+"%", "%"+q+"%", "%"+q+"%")
	}

	if pattern := strings.TrimSpace(c.Query("regex")); pattern != "" {
		where = append(where, "(t.name ~* ? or exists (select 1 from torrent_files f where f.info_hash = t.info_hash and f.path ~* ?))")
		args = append(args, pattern, pattern)
	}

	for _, term := range splitList(c.Query("include")) {
		where = append(where, "t.name ilike ?")
		args = append(args, "%"+term+"%")
	}

	for _, term := range splitList(c.Query("exclude")) {
		where = append(where, "t.name not ilike ?")
		args = append(args, "%"+term+"%")
	}

	if v := c.Query("minSize"); v != "" {
		if n, e := strconv.ParseUint(v, 10, 64); e == nil {
			where = append(where, "t.size >= ?")
			args = append(args, n)
		}
	}

	if v := c.Query("maxSize"); v != "" {
		if n, e := strconv.ParseUint(v, 10, 64); e == nil {
			where = append(where, "t.size <= ?")
			args = append(args, n)
		}
	}

	if v := c.Query("minFiles"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			where = append(where, "coalesce(t.files_count, 0) >= ?")
			args = append(args, n)
		}
	}

	if v := c.Query("maxFiles"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			where = append(where, "coalesce(t.files_count, 0) <= ?")
			args = append(args, n)
		}
	}

	switch strings.ToLower(c.Query("source")) {
	case "dht":
		where = append(where, "exists (select 1 from torrents_torrent_sources s where s.info_hash = t.info_hash and s.source = 'dht')")
	case "tracker":
		where = append(where, "exists (select 1 from torrents_torrent_sources s where s.info_hash = t.info_hash and s.source <> 'dht')")
	case "both":
		where = append(where, "exists (select 1 from torrents_torrent_sources s where s.info_hash = t.info_hash and s.source = 'dht') and exists (select 1 from torrents_torrent_sources s2 where s2.info_hash = t.info_hash and s2.source <> 'dht')")
	}

	return where, args
}

func torrentOrder(c *gin.Context) (column, direction string) {
	column = "t.created_at"

	switch strings.ToLower(c.Query("sort")) {
	case "name":
		column = "t.name"
	case "size":
		column = "t.size"
	case "seeders":
		column = "seeders"
	case "leechers":
		column = "leechers"
	}

	direction = "desc"
	if strings.EqualFold(c.Query("order"), "asc") {
		direction = "asc"
	}

	return column, direction
}

var _ = time.Now
