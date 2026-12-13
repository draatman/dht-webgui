package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/bitmagnet-io/bitmagnet/internal/tracker"
	"github.com/gin-gonic/gin"
)

func (h *handlers) requireTrackers(c *gin.Context) bool {
	if h.trackers == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "tracker manager unavailable"})
		return false
	}

	return true
}

func (h *handlers) listTrackers(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	list, err := h.trackers.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"trackers": list})
}

func (h *handlers) trackerStats(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	st, err := h.trackers.Stats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, st)
}

func (h *handlers) addTracker(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	var body struct {
		URL   string `json:"url"`
		Label string `json:"label"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	t, err := h.trackers.Add(body.URL, body.Label)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, tracker.ErrUnsupportedScheme) {
			status = http.StatusBadRequest
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, t)
}

func (h *handlers) importTrackers(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	var body struct {
		// Text is a newline/space separated list of tracker URLs.
		Text   string   `json:"text"`
		URLs   []string `json:"urls"`
		Origin string   `json:"origin"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	urls := append([]string{}, body.URLs...)
	for _, line := range strings.FieldsFunc(body.Text, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ' '
	}) {
		urls = append(urls, line)
	}

	added, skipped, err := h.trackers.Import(urls, body.Origin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"added": added, "skipped": skipped})
}

func (h *handlers) importTrackersFromTorrents(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	added, err := h.trackers.ImportFromTorrents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"added": added})
}

func (h *handlers) updateTracker(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var body struct {
		Label  *string `json:"label"`
		Status *string `json:"status"`
	}

	if bindErr := c.ShouldBindJSON(&body); bindErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": bindErr.Error()})
		return
	}

	t, err := h.trackers.Update(id, body.Label, body.Status)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, tracker.ErrTrackerNotFound) {
			status = http.StatusNotFound
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, t)
}

func (h *handlers) deleteTracker(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if delErr := h.trackers.Delete(id); delErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": delErr.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

func (h *handlers) scrapeTorrent(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	results, err := h.trackers.Scrape(c.Param("infoHash"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"scrapes": results})
}

func (h *handlers) trackerPeers(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	peers, err := h.trackers.Peers(c.Param("infoHash"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"peers": peers, "count": len(peers)})
}

func (h *handlers) torrentTrackers(c *gin.Context) {
	if !h.requireTrackers(c) {
		return
	}

	list, err := h.trackers.TorrentTrackers(c.Param("infoHash"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"scrapes": list})
}
