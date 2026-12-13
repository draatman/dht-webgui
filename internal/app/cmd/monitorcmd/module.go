package monitorcmd

import (
	"github.com/bitmagnet-io/bitmagnet/internal/app/cmd/monitorcmd"
	"github.com/bitmagnet-io/bitmagnet/internal/monitoring"
	"go.uber.org/fx"
)

func New(p monitoring.Manager) *cobra.Command {
	return monitorcmd.New(monitorcmd.Params{
		MonitoringManager: p,
	})
}