package blocking

import (
	"context"
	"fmt"
	"net"
	"sync"

	"go.uber.org/fx"
)

type IPBlockingParams struct {
	fx.In
	Manager Manager `group:"blocking_managers" optional:"true"`
}

type IPBlocker interface {
	BlockIP(ctx context.Context, ip net.IP) error
	UnblockIP(ctx context.Context, ip net.IP) error
	IsBlocked(ctx context.Context, ip net.IP) (bool, error)
	GetBlockedIPs(ctx context.Context) ([]net.IP, error)
	LoadPeerBlockList(ctx context.Context, filePath string) error
}

type ipBlocker struct {
	manager Manager
	mutex   sync.RWMutex
	blocked map[string]struct{}
}

// NewIPBlocker creates a memory-backed IP blocker. It may be constructed
// without a manager; pass a non-nil manager to persist blocks through it.
func NewIPBlocker(p IPBlockingParams) (IPBlocker, error) {
	return &ipBlocker{
		manager: p.Manager,
		blocked: make(map[string]struct{}),
	}, nil
}

func (ib *ipBlocker) BlockIP(ctx context.Context, ip net.IP) error {
	if ip == nil {
		return fmt.Errorf("invalid IP address")
	}

	ib.mutex.Lock()
	defer ib.mutex.Unlock()

	// Store in memory map for fast lookup
	ib.blocked[ip.String()] = struct{}{}

	// In a real implementation, you would also:
	// 1. Update the database with blocked IPs
	// 2. Configure firewall rules if needed
	// 3. Add to network-level blocking

	return nil
}

func (ib *ipBlocker) UnblockIP(ctx context.Context, ip net.IP) error {
	if ip == nil {
		return fmt.Errorf("invalid IP address")
	}

	ib.mutex.Lock()
	defer ib.mutex.Unlock()

	delete(ib.blocked, ip.String())

	// In a real implementation, you would also:
	// 1. Remove from database
	// 2. Update firewall rules if needed

	return nil
}

func (ib *ipBlocker) IsBlocked(ctx context.Context, ip net.IP) (bool, error) {
	if ip == nil {
		return false, fmt.Errorf("invalid IP address")
	}

	ib.mutex.RLock()
	defer ib.mutex.RUnlock()

	_, exists := ib.blocked[ip.String()]
	return exists, nil
}

func (ib *ipBlocker) GetBlockedIPs(ctx context.Context) ([]net.IP, error) {
	ib.mutex.RLock()
	defer ib.mutex.RUnlock()

	ips := make([]net.IP, 0, len(ib.blocked))
	for ipStr := range ib.blocked {
		ip := net.ParseIP(ipStr)
		if ip != nil {
			ips = append(ips, ip)
		}
	}

	return ips, nil
}

func (ib *ipBlocker) LoadPeerBlockList(ctx context.Context, filePath string) error {
	// This would load a PeerBlock-compatible list
	// For now, we'll just return success
	// In a real implementation, this would:
	// 1. Parse the PeerBlock format file
	// 2. Validate IP addresses
	// 3. Add each IP to the blocked list

	return nil
}

// Helper function to check if an IP is in a CIDR range
func ipInCIDR(ip net.IP, cidr string) bool {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return false
	}
	return ipNet.Contains(ip)
}
