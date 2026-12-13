package api

import (
	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/geoip"
	"github.com/bitmagnet-io/bitmagnet/internal/httpserver"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/bitmagnet-io/bitmagnet/internal/tracker"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Params struct {
	fx.In
	Events   events.Bus
	GeoIP    geoip.Loader
	Trackers tracker.Manager
	DB       lazy.Lazy[*gorm.DB]
	Logger   *zap.SugaredLogger
}

type Result struct {
	fx.Out
	Option httpserver.Option `group:"http_server_options"`
}

func New(p Params) Result {
	return Result{
		Option: &builder{
			handlers: &handlers{
				events:   p.Events,
				geoip:    p.GeoIP,
				trackers: p.Trackers,
				db:       p.DB,
				logger:   p.Logger.Named("api"),
			},
		},
	}
}

type builder struct {
	handlers *handlers
}

func (*builder) Key() string {
	return "api"
}

func (b *builder) Apply(e *gin.Engine) error {
	b.handlers.register(e)

	return nil
}

type handlers struct {
	events   events.Bus
	geoip    geoip.Loader
	trackers tracker.Manager
	db       lazy.Lazy[*gorm.DB]
	logger   *zap.SugaredLogger
}
