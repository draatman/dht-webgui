// Package api exposes the REST + SSE endpoints consumed by the inspector web UI:
// live connections, logs, IP inspection, GeoIP status/upload, trackers and
// torrent search. It is registered as an httpserver.Option.
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *handlers) register(r *gin.Engine) {
	api := r.Group("/api")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Live streams (SSE).
	api.GET("/events/stream", h.streamConnections)
	api.GET("/logs/stream", h.streamLogs)

	// Recent history.
	api.GET("/connections", h.listConnections)
	api.GET("/logs", h.listLogs)
	api.GET("/stats", h.getStats)
	api.GET("/ips/top", h.topIPs)
	api.GET("/ips/:ip", h.getIP)

	// GeoIP.
	api.GET("/geoip/status", h.geoipStatus)
	api.POST("/geoip/reload", h.geoipReload)
	api.POST("/geoip/upload", h.geoipUpload)

	// Trackers.
	api.GET("/trackers", h.listTrackers)
	api.POST("/trackers", h.addTracker)
	api.POST("/trackers/import", h.importTrackers)
	api.POST("/trackers/import-from-torrents", h.importTrackersFromTorrents)
	api.PATCH("/trackers/:id", h.updateTracker)
	api.DELETE("/trackers/:id", h.deleteTracker)
	api.GET("/trackers/stats", h.trackerStats)
	api.POST("/trackers/scrape/:infoHash", h.scrapeTorrent)
	api.POST("/trackers/peers/:infoHash", h.trackerPeers)
	api.GET("/trackers/torrent/:infoHash", h.torrentTrackers)

	// Torrents.
	api.GET("/torrents", h.listTorrents)
	api.GET("/torrents/:infoHash", h.getTorrent)
	api.GET("/torrents/:infoHash/files", h.getTorrentFiles)
}
