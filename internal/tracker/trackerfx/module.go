package trackerfx

import (
	"context"

	"github.com/bitmagnet-io/bitmagnet/internal/config/configfx"
	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/bitmagnet-io/bitmagnet/internal/tracker"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type params struct {
	fx.In
	Config tracker.Config
	DB     lazy.Lazy[*gorm.DB]
	Events events.Bus
	Logger *zap.SugaredLogger
}

func New() fx.Option {
	return fx.Module(
		"tracker",
		configfx.NewConfigModule[tracker.Config]("tracker", tracker.NewDefaultConfig()),
		fx.Provide(fx.Annotate(
			func(p params) tracker.Manager {
				return tracker.NewManager(p.Config, p.DB, p.Events, p.Logger)
			},
			fx.As(new(tracker.Manager)),
		)),
		fx.Invoke(func(lc fx.Lifecycle, m tracker.Manager) {
			lc.Append(fx.Hook{
				OnStart: func(context.Context) error {
					m.Start()

					return nil
				},
				OnStop: func(context.Context) error {
					m.Stop()

					return nil
				},
			})
		}),
	)
}
