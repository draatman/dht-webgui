package blockcmd

import (
	"github.com/bitmagnet-io/bitmagnet/internal/app/cmd/blockcmd"
	"github.com/bitmagnet-io/bitmagnet/internal/blocking"
	"go.uber.org/fx"
)

func New(p blocking.Manager) *cobra.Command {
	return blockcmd.New(blockcmd.Params{
		BlockingManager: p,
	})
}