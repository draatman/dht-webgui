package api

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/gin-gonic/gin"
)

func queryLimit(c *gin.Context, defaultValue, max int) int {
	value, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultValue)))
	if err != nil || value < 1 {
		return defaultValue
	}
	if value > max {
		return max
	}
	return value
}

func validInfoHash(hash string) bool {
	if len(hash) != 40 && len(hash) != 64 {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

func (s *Server) listTorrents(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit := queryLimit(c, 50, 200)
	torrents, total, err := s.cfg.DB.SearchTorrents(strings.TrimSpace(c.Query("q")), limit, offset)
	if err != nil {
		s.cfg.Logger.Errorf("search torrents: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "search failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(torrents), "total": total, "limit": limit, "offset": offset, "torrents": torrents})
}

func (s *Server) resolveTorrent(ctx context.Context, hash string) (*database.Torrent, error) {
	hash = strings.ToLower(hash)
	if !validInfoHash(hash) {
		return nil, fmt.Errorf("invalid infohash")
	}
	t, err := s.cfg.DB.GetTorrent(hash)
	if err != nil {
		return nil, err
	}
	if t != nil && t.MetadataFetched && s.cfg.Store.Exists(hash) {
		return t, nil
	}
	if s.cfg.Resolver == nil {
		return t, nil
	}
	return s.cfg.Resolver.Resolve(ctx, hash)
}

func (s *Server) getTorrent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()
	t, err := s.resolveTorrent(ctx, c.Param("infohash"))
	if err != nil {
		s.cfg.Logger.Debugf("resolve torrent: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "metadata unavailable"})
		return
	}
	if t == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "torrent not found"})
		return
	}
	t.StoragePath = ""
	c.JSON(http.StatusOK, t)
}

func (s *Server) downloadTorrent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()
	hash := strings.ToLower(c.Param("infohash"))
	t, err := s.resolveTorrent(ctx, hash)
	if err != nil || t == nil || !t.MetadataFetched {
		c.JSON(http.StatusNotFound, gin.H{"error": "metadata unavailable"})
		return
	}
	file, err := s.cfg.Store.Open(hash)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "torrent file not found"})
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to stat torrent"})
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.torrent\"", hash))
	c.DataFromReader(http.StatusOK, info.Size(), "application/x-bittorrent", file, nil)
}

func (s *Server) getScrapes(c *gin.Context) {
	scrapes, err := s.cfg.DB.LatestTrackerScrapes(queryLimit(c, 100, 500))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read scrapes"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(scrapes), "scrapes": scrapes})
}
