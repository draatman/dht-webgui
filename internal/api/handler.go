package api

import (
	"context"
	"net/http"

	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type MetadataResolver interface {
	Resolve(context.Context, string) (*database.Torrent, error)
}

type Config struct {
	DB        *database.DB
	Store     *storage.Storage
	Logger    *zap.SugaredLogger
	Resolver  MetadataResolver
	LiveStats func() database.Stats
}

type Server struct {
	cfg    Config
	router *gin.Engine
}

func New(cfg Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	if cfg.Logger == nil {
		cfg.Logger = zap.NewNop().Sugar()
	}
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	s := &Server{cfg: cfg, router: router}
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/torrents", s.listTorrents)
	router.GET("/torrents/:infohash", s.getTorrent)
	router.GET("/torrents/:infohash/file", s.getTorrentFile)
	router.GET("/torrents/:infohash/download", s.downloadTorrent)
	router.GET("/stats", s.getStats)
	router.GET("/peers", s.getPeers)
	router.GET("/peers/map", s.getPeersMap)
	router.GET("/scrapes", s.getScrapes)
	router.GET("/dht/neighbors", s.getDHTNeighbors)
	router.GET("/peers/sources", s.getPeerSources)
	router.GET("/downloads", s.getDownloads)
	router.GET("/dht/metadata/:hash/status", s.getMetadataJobStatus)
	return s
}

func (s *Server) getStats(c *gin.Context) {
	if s.cfg.LiveStats != nil {
		c.JSON(http.StatusOK, s.cfg.LiveStats())
		return
	}
	stats, err := s.cfg.DB.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read stats"})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (s *Server) Router() http.Handler { return s.router }
