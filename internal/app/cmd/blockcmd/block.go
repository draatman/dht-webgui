package blockcmd

import (
	"context"
	"fmt"
	"net"

	"github.com/bitmagnet-io/bitmagnet/internal/blocking"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/spf13/cobra"
)

type Params struct {
	BlockingManager blocking.Manager
}

func New(p Params) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "block",
		Short: "Block IPs or torrents",
		Long:  `Block IP addresses or torrent hashes`,
	}

	blockIPCmd := &cobra.Command{
		Use:   "ip [ip]",
		Short: "Block an IP address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			
			ip := net.ParseIP(args[0])
			if ip == nil {
				return fmt.Errorf("invalid IP address: %s", args[0])
			}
			
			if err := p.BlockingManager.IPBlocker().BlockIP(ctx, ip); err != nil {
				return fmt.Errorf("failed to block IP: %w", err)
			}
			
			fmt.Printf("Successfully blocked IP: %s\n", ip.String())
			return nil
		},
	}
	
	blockTorrentCmd := &cobra.Command{
		Use:   "torrent [hash]",
		Short: "Block a torrent by hash",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			
			hash, err := protocol.NewID(args[0])
			if err != nil {
				return fmt.Errorf("invalid hash: %w", err)
			}
			
			if err := p.BlockingManager.Block(ctx, []protocol.ID{hash}, true); err != nil {
				return fmt.Errorf("failed to block torrent: %w", err)
			}
			
			fmt.Printf("Successfully blocked torrent: %s\n", hash.String())
			return nil
		},
	}
	
	cmd.AddCommand(blockIPCmd)
	cmd.AddCommand(blockTorrentCmd)
	
	return cmd
}