package alertsfx

import (
	"github.com/bitmagnet-io/bitmagnet/internal/alerts"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"alerts",
		fx.Provide(
			alerts.New,
		),
	)
}
