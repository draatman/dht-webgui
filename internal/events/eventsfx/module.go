package eventsfx

import (
	"context"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"events",
		fx.Provide(fx.Annotate(
			events.NewBus,
			fx.As(new(events.Bus)),
		)),
		fx.Invoke(func(lc fx.Lifecycle, bus events.Bus) {
			lc.Append(fx.Hook{
				OnStop: func(context.Context) error {
					bus.Stop()

					return nil
				},
			})
		}),
	)
}
