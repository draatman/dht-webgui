package monitorcmd

import (
	"fmt"

	"github.com/bitmagnet-io/bitmagnet/internal/monitoring"
	"github.com/urfave/cli/v2"
	"go.uber.org/fx"
)

type Params struct {
	fx.In
	Manager monitoring.Manager
}

type Result struct {
	fx.Out
	Command *cli.Command `group:"commands"`
}

func New(p Params) (Result, error) {
	return Result{
		Command: &cli.Command{
			Name:        "monitor",
			Usage:       "Monitor system resources",
			Description: "Monitor system resources and performance metrics",
			Action: func(ctx *cli.Context) error {
				if err := p.Manager.CheckResources(ctx.Context); err != nil {
					return fmt.Errorf("resource check failed: %w", err)
				}

				fmt.Println("Resource check completed successfully")
				return nil
			},
		},
	}, nil
}
