package webui

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/draatman/bitmagnet-extended/internal/api"
	"github.com/draatman/bitmagnet-extended/internal/events"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Config struct {
	ListenAddr string
	ListenPort int
	Logger     *zap.SugaredLogger
	API        *api.Server
	Events     *events.Broker
}

type Server struct {
	cfg     Config
	router  *gin.Engine
	httpSrv *http.Server
}

func New(cfg Config) *Server {
	if cfg.Logger == nil {
		cfg.Logger = zap.NewNop().Sugar()
	}
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(indexHTML)) })
	router.GET("/live-stats", func(c *gin.Context) { c.Request.URL.Path = "/stats"; cfg.API.Router().ServeHTTP(c.Writer, c.Request) })
	router.GET("/live-log", func(c *gin.Context) { streamEvents(c, cfg.Events) })
	router.Any("/api/*path", func(c *gin.Context) {
		c.Request.URL.Path = c.Param("path")
		cfg.API.Router().ServeHTTP(c.Writer, c.Request)
	})
	return &Server{cfg: cfg, router: router}
}

func streamEvents(c *gin.Context, broker *events.Broker) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	c.Writer.Flush()
	if broker == nil {
		return
	}
	ch, cancel := broker.Subscribe()
	defer cancel()
	c.SSEvent("message", events.Event{Type: "connected", Message: "Live crawler stream connected", Timestamp: time.Now().UTC()})
	c.Writer.Flush()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case event, ok := <-ch:
			if !ok {
				return
			}
			c.SSEvent("message", event)
			c.Writer.Flush()
		case now := <-heartbeat.C:
			c.SSEvent("message", events.Event{Type: "heartbeat", Message: "connected", Timestamp: now.UTC()})
			c.Writer.Flush()
		}
	}
}

func (s *Server) Start(ctx context.Context) error {
	address := fmt.Sprintf("%s:%d", s.cfg.ListenAddr, s.cfg.ListenPort)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	s.httpSrv = &http.Server{Handler: s.router, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	s.cfg.Logger.Infof("Web UI listening on http://%s", address)
	errCh := make(chan error, 1)
	go func() { errCh <- s.httpSrv.Serve(listener) }()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.httpSrv.Shutdown(shutdownCtx)
	}
}

func (s *Server) Stop(ctx context.Context) {
	if s.httpSrv != nil {
		_ = s.httpSrv.Shutdown(ctx)
	}
}
