package webui

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/draatman/bitmagnet-extended/internal/api"
	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/geoip"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Config struct {
	ListenAddr string
	ListenPort int
	DB         *database.DB
	Store      *storage.Storage
	Geo        *geoip.Lookup
	Logger     *zap.SugaredLogger
	API        *api.Server
}

type Server struct {
	cfg      Config
	router   *gin.Engine
	httpSrv  *http.Server
}

func New(cfg Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, indexHTML)
	})

	router.GET("/live-stats", func(c *gin.Context) {
		stats, err := cfg.DB.GetStats()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, stats)
	})

	router.GET("/live-log", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")

		c.SSEvent("message", gin.H{
			"type":       "connected",
			"message":    "Live log stream connected",
			"timestamp":  time.Now().Format("15:04:05"),
		})

		select {
		case <-c.Request.Context().Done():
			return
		case <-time.After(30 * time.Second):
			c.SSEvent("message", gin.H{
				"type":       "heartbeat",
				"timestamp":  time.Now().Format("15:04:05"),
			})
		}
	})

	router.Group("/api").Any("/*path", func(c *gin.Context) {
		c.Request.URL.Path = c.Param("path")
		cfg.API.Router().ServeHTTP(c.Writer, c.Request)
	})

	s := &Server{cfg: cfg, router: router}
	return s
}

func (s *Server) Start(ctx context.Context) error {
	addr := s.cfg.ListenAddr
	port := s.cfg.ListenPort

	s.httpSrv = &http.Server{
		Addr:    addr + ":" + strconv.Itoa(port),
		Handler: s.router,
	}

	s.cfg.Logger.Infof("Web UI server starting on %s:%d", addr, port)

	go func() {
		if err := s.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.cfg.Logger.Fatalf("Web UI server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpSrv.Shutdown(shutdownCtx)
}

func (s *Server) Stop(ctx context.Context) {
	if s.httpSrv != nil {
		s.httpSrv.Shutdown(ctx)
	}
}