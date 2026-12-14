package blockcmd

import (
	"fmt"
	"net"

	"github.com/bitmagnet-io/bitmagnet/internal/blocking"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/urfave/cli/v2"
	"go.uber.org/fx"
)

type Params struct {
	fx.In
	Manager lazy.Lazy[blocking.Manager]
}

type Result struct {
	fx.Out
	Command *cli.Command `group:"commands"`
}

func New(p Params) (Result, error) {
	return Result{
		Command: &cli.Command{
			Name:        "block",
			Usage:       "Block IPs or torrents",
			Description: "Block IP addresses or torrent hashes",
			Subcommands: []*cli.Command{
				{
					Name:      "ip",
					Usage:     "Block an IP address",
					ArgsUsage: "[ip]",
					Action: func(ctx *cli.Context) error {
						if ctx.Args().Len() != 1 {
							return fmt.Errorf("expected exactly 1 argument: the IP address")
						}

						ip := net.ParseIP(ctx.Args().First())
						if ip == nil {
							return fmt.Errorf("invalid IP address: %s", ctx.Args().First())
						}

						m, err := p.Manager.Get()
						if err != nil {
							return err
						}

						if err := m.IPBlocker().BlockIP(ctx.Context, ip); err != nil {
							return fmt.Errorf("failed to block IP: %w", err)
						}

						fmt.Printf("Successfully blocked IP: %s\n", ip.String())
						return nil
					},
				},
				{
					Name:      "torrent",
					Usage:     "Block a torrent by hash",
					ArgsUsage: "[hash]",
					Action: func(ctx *cli.Context) error {
						if ctx.Args().Len() != 1 {
							return fmt.Errorf("expected exactly 1 argument: the infohash")
						}

						hash, err := protocol.ParseID(ctx.Args().First())
						if err != nil {
							return fmt.Errorf("invalid hash: %w", err)
						}

						m, err := p.Manager.Get()
						if err != nil {
							return err
						}

						if err := m.Block(ctx.Context, []protocol.ID{hash}, true); err != nil {
							return fmt.Errorf("failed to block torrent: %w", err)
						}

						fmt.Printf("Successfully blocked torrent: %s\n", hash.String())
						return nil
					},
				},
			},
		},
	}, nil
}
