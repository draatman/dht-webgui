package api

import (
	"net/http"
	"strconv"

	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/geoip"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Config struct {
	DB      *database.DB
	Store   *storage.Storage
	Geo     *geoip.Lookup
	Logger  *zap.SugaredLogger
	BaseURL string
}

type Server struct {
	cfg Config
	router *gin.Engine
}

func New(cfg Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	s := &Server{cfg: cfg, router: router}

	// API routes (no /api prefix - webui proxy provides it)
	router.GET("/torrents", s.listTorrents)
	router.GET("/torrents/:infohash", s.getTorrent)
	router.GET("/stats", s.getStats)
	router.GET("/peers", s.getPeers)
	router.GET("/peers/map", s.getPeersMap)

	return s
}

func (s *Server) listTorrents(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	torrents, err := s.cfg.DB.ListTorrents(limit)
	if err != nil {
		s.cfg.Logger.Errorf("failed to list torrents: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list torrents"})
		return
	}

	if torrents == nil {
		torrents = []database.Torrent{}
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(torrents),
		"torrents": torrents,
	})
}

func (s *Server) getTorrent(c *gin.Context) {
	infoHash := c.Param("infohash")

	t, err := s.cfg.DB.GetTorrent(infoHash)
	if err != nil {
		s.cfg.Logger.Errorf("failed to get torrent %s: %v", infoHash, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get torrent"})
		return
	}

	if t == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "torrent not found"})
		return
	}

	c.JSON(http.StatusOK, t)
}

func (s *Server) getStats(c *gin.Context) {
	stats, err := s.cfg.DB.GetStats()
	if err != nil {
		s.cfg.Logger.Errorf("failed to get stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (s *Server) getPeers(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 100
	}

	peers, err := s.cfg.DB.GetPeersForMap(limit)
	if err != nil {
		s.cfg.Logger.Errorf("failed to get peers: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get peers"})
		return
	}

	if peers == nil {
		peers = []database.Peer{}
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(peers),
		"peers": peers,
	})
}

func (s *Server) getPeersMap(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "500")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 500
	}

	peers, err := s.cfg.DB.GetPeersForMap(limit)
	if err != nil {
		s.cfg.Logger.Errorf("failed to get map peers: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get map peers"})
		return
	}

	if peers == nil {
		peers = []database.Peer{}
	}

	// Format for map display
	type MapPeer struct {
		IP       string  `json:"ip"`
		Port     int     `json:"port"`
		InfoHash string  `json:"info_hash"`
		Country  string  `json:"country,omitempty"`
		ISP      string  `json:"isp,omitempty"`
		Lat      float64 `json:"lat,omitempty"`
		Lon      float64 `json:"lon,omitempty"`
		LastSeen string  `json:"last_seen,omitempty"`
		HitCount int     `json:"hit_count"`
	}

	mapPeers := make([]MapPeer, 0, len(peers))
	for _, p := range peers {
		mapPeers = append(mapPeers, MapPeer{
			IP:       p.IP,
			Port:     p.Port,
			InfoHash: p.InfoHash,
			Country:  p.Country,
			ISP:      p.ISP,
			Lat:      p.Lat,
			Lon:      p.Lon,
			LastSeen: p.LastSeen.Format("2006-01-02 15:04:05"),
			HitCount: p.HitCount,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(mapPeers),
		"peers": mapPeers,
	})
}

func (s *Server) Router() http.Handler {
	return s.router
}