package api

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/geoip"
	"github.com/gin-gonic/gin"
)

func (h *handlers) geoipStatus(c *gin.Context) {
	if h.geoip == nil {
		c.JSON(http.StatusOK, geoip.Status{})
		return
	}

	st := h.geoip.Status()
	st.CountryNames = nil // keep the payload small
	c.JSON(http.StatusOK, st)
}

func (h *handlers) geoipReload(c *gin.Context) {
	if h.geoip == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "geoip disabled"})
		return
	}

	err := h.geoip.Reload()
	st := h.geoip.Status()
	st.CountryNames = nil

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "status": st})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": st})
}

// geoipUpload accepts a multipart upload with fields "role" and "file".
func (h *handlers) geoipUpload(c *gin.Context) {
	if h.geoip == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "geoip disabled"})
		return
	}

	role := strings.TrimSpace(c.PostForm("role"))
	if role == "" {
		role = strings.TrimSpace(c.Query("role"))
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing 'file' field: " + err.Error()})
		return
	}

	if fileHeader.Size > 512<<20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 512MB)"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer f.Close()

	var reader io.Reader = f
	if strings.HasSuffix(strings.ToLower(fileHeader.Filename), ".zip") {
		entry, zipErr := geoipZipEntry(f, fileHeader.Size, role)
		if zipErr != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": zipErr.Error()})
			return
		}
		defer entry.Close()
		reader = entry
	}

	path, err := h.geoip.Upload(role, reader)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, geoip.ErrUnknownRole) {
			status = http.StatusBadRequest
		}

		if errors.Is(err, geoip.ErrInvalidDatabase) {
			status = http.StatusUnprocessableEntity
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	st := h.geoip.Status()
	st.CountryNames = nil

	h.logger.Infof("geoip upload: role=%s path=%s", role, path)
	c.JSON(http.StatusOK, gin.H{"path": path, "status": st})
}

// geoipZipEntry streams only the requested database; archive paths are never extracted.
func geoipZipEntry(f multipart.File, size int64, role string) (io.ReadCloser, error) {
	names := map[string]string{
		"city": "GeoLite2-City.mmdb", "asn": "GeoLite2-ASN.mmdb",
		"country": "GeoLite2-Country.mmdb",
	}
	name, ok := names[strings.ToLower(strings.TrimSpace(role))]
	if !ok {
		return nil, geoip.ErrUnknownRole
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, fmt.Errorf("invalid ZIP: %w", err)
	}
	var selected *zip.File
	for _, entry := range z.File {
		if path.Base(entry.Name) != name {
			continue
		}
		if selected != nil || !entry.Mode().IsRegular() || entry.UncompressedSize64 > 512<<20 {
			return nil, fmt.Errorf("ZIP must contain one regular %s under 512MB", name)
		}
		selected = entry
	}
	if selected == nil {
		return nil, fmt.Errorf("ZIP does not contain %s", name)
	}
	if selected.Method != zip.Store && selected.Method != zip.Deflate {
		return nil, fmt.Errorf("unsupported ZIP compression method %d; extract %s and upload the MMDB", selected.Method, name)
	}
	return selected.Open()
}

// getIP returns the full Honeypot-style inspector payload for one IP.
func (h *handlers) getIP(c *gin.Context) {
	ip := strings.TrimSpace(c.Param("ip"))
	var before uint64
	if raw := c.Query("before"); raw != "" {
		value, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || value == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid history cursor"})
			return
		}
		before = value
	}

	stats, ok := h.events.IPStats(ip)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "ip not seen"})
		return
	}

	payload := gin.H{
		"stats": stats,
	}

	if h.geoip != nil {
		if addr, err := parseAddr(ip); err == nil {
			loc := h.geoip.Lookup(addr)
			payload["geo"] = loc
		}
	}

	// Include hashes still present in the global history, even if they have
	// aged out of the per-IP summary.
	connections, found := h.events.ConnectionsForIP(ip, before, 201)
	if !found {
		c.JSON(http.StatusGone, gin.H{"error": "history cursor expired; reload the inspector"})
		return
	}
	if len(connections) > 200 {
		connections = connections[:200]
		payload["nextBefore"] = connections[len(connections)-1].ID
	}
	hashes := append([]string{}, stats.InfoHashes...)
	seen := make(map[string]bool, len(hashes))
	for _, hash := range hashes {
		seen[hash] = true
	}
	for _, conn := range connections {
		if conn.InfoHash != "" && !seen[conn.InfoHash] {
			hashes = append(hashes, conn.InfoHash)
			seen[conn.InfoHash] = true
		}
	}

	refs := make([]events.TorrentRef, 0, len(hashes))
	var missing [][]byte
	for _, ih := range hashes {
		if ref, found := h.events.TorrentRef(ih); found {
			refs = append(refs, ref)
		} else {
			refs = append(refs, events.TorrentRef{InfoHash: ih})
			if raw, err := decodeHex(ih); err == nil {
				missing = append(missing, raw)
			}
		}
	}

	if len(missing) > 0 {
		db, err := h.db.Get()
		if err == nil {
			var rows []struct {
				Hash       string
				Name       string
				Size       int64
				FilesCount *int
			}
			err = db.Raw(`select encode(info_hash, 'hex') as hash, name, size, files_count
from torrents where info_hash in ?`, missing).Scan(&rows).Error
			if err == nil {
				byHash := make(map[string]events.TorrentRef, len(rows))
				for _, row := range rows {
					files := 0
					if row.FilesCount != nil {
						files = *row.FilesCount
					}
					byHash[row.Hash] = events.TorrentRef{InfoHash: row.Hash, Name: row.Name, Size: uint64(row.Size), Files: files}
				}
				for i, ref := range refs {
					if found, ok := byHash[strings.ToLower(ref.InfoHash)]; ok {
						refs[i] = found
					}
				}
			}
		}
		if err != nil {
			h.logger.Warnf("loading torrent details for IP inspector: %v", err)
			payload["torrentWarning"] = "Some torrent details could not be loaded."
		}
	}
	payload["torrents"] = refs
	payload["connections"] = connections

	// Resolve reverse DNS asynchronously and cache it on the bus.
	if stats.ReverseDNS == "" {
		go h.resolveReverseDNS(ip)
	}

	c.JSON(http.StatusOK, payload)
}
