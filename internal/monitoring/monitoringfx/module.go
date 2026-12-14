package monitoringfx

import (
	"github.com/bitmagnet-io/bitmagnet/internal/monitoring"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"monitoring",
		fx.Provide(
			monitoring.New,
		),
	)
}
