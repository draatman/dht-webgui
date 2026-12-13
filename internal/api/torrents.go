package api

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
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
	// Return JSON metadata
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

// getTorrentFile downloads and serves the actual .torrent file
func (s *Server) getTorrentFile(c *gin.Context) {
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
	
	// Use storage.Path to get the torrent file path
	torrentPath, err := s.cfg.Store.Path(t.InfoHash)
	if err != nil {
		s.cfg.Logger.Debugf("get torrent path: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "torrent file not found"})
		return
	}
	
	// Verify file exists before serving
	if _, err := os.Stat(torrentPath); os.IsNotExist(err) {
		s.cfg.Logger.Debugf("torrent file doesn't exist: %s", torrentPath)
		c.JSON(http.StatusNotFound, gin.H{"error": "torrent file not found"})
		return
	}
	
	// Serve the .torrent file with correct content-type (default for File())
	c.File(torrentPath)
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

// getDHTNeighbors returns local DHT routing nodes for the map/connection display.
func (s *Server) getDHTNeighbors(c *gin.Context) {
	nodes, err := s.cfg.DB.ListDHTNodes(queryLimit(c, 200, 2000))
	if err != nil {
		s.cfg.Logger.Errorf("list DHT nodes: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list DHT neighbors"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(nodes), "nodes": nodes})
}

// getPeerSources returns counts grouped by peer source for the connection ticker.
func (s *Server) getPeerSources(c *gin.Context) {
	sources, err := s.cfg.DB.CountBySource()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count sources"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sources": sources})
}

// getDownloads returns all locally archived .torrent files.
func (s *Server) getDownloads(c *gin.Context) {
	downloads, err := s.cfg.Store.GetDownloads()
	if err != nil {
		s.cfg.Logger.Errorf("get downloads: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get downloads"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(downloads), "downloads": downloads})
}

// getMetadataJobStatus returns metadata availability status for a specific hash.
func (s *Server) getMetadataJobStatus(c *gin.Context) {
	hash := strings.ToLower(c.Param("hash"))
	t, err := s.cfg.DB.GetTorrent(hash)
	if err != nil || t == nil {
		c.JSON(http.StatusOK, gin.H{"status": "unknown", "hash": hash})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"hash":            hash,
		"name":            t.Name,
		"size":            t.Size,
		"files_count":     len(t.Files),
		"metadata_fetched": t.MetadataFetched,
		"status":          map[bool]string{true: "complete", false: "discovered"}[t.MetadataFetched],
	})
}
