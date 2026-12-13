package api

import (
	"errors"
	"net/http"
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

	if fileHeader.Size > 2<<30 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 2GB)"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer f.Close()

	path, err := h.geoip.Upload(role, f)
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

// getIP returns the full Honeypot-style inspector payload for one IP.
func (h *handlers) getIP(c *gin.Context) {
	ip := strings.TrimSpace(c.Param("ip"))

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

	// Resolve torrent names for associated infohashes.
	refs := make([]events.TorrentRef, 0, len(stats.InfoHashes))
	for _, ih := range stats.InfoHashes {
		if ref, found := h.events.TorrentRef(ih); found {
			refs = append(refs, ref)
		} else {
			refs = append(refs, events.TorrentRef{InfoHash: ih})
		}
	}

	payload["torrents"] = refs

	// Resolve reverse DNS asynchronously and cache it on the bus.
	if stats.ReverseDNS == "" {
		go h.resolveReverseDNS(ip)
	}

	c.JSON(http.StatusOK, payload)
}
