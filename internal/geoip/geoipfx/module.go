package geoipfx

import (
	"context"

	"github.com/bitmagnet-io/bitmagnet/internal/config/configfx"
	"github.com/bitmagnet-io/bitmagnet/internal/geoip"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"geoip",
		configfx.NewConfigModule[geoip.Config]("geoip", geoip.NewDefaultConfig()),
		fx.Provide(geoip.New),
		fx.Invoke(func(lc fx.Lifecycle, l geoip.Loader) {
			lc.Append(fx.Hook{
				OnStart: func(context.Context) error {
					l.Start()

					return nil
				},
				OnStop: func(context.Context) error {
					l.Stop()

					return nil
				},
			})
		}),
	)
}
