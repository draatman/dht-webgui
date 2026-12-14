package blocking

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIPBlocking(t *testing.T) {
	ipBlocker, err := NewIPBlocker(IPBlockingParams{})
	assert.NoError(t, err)

	ctx := context.Background()
	ip := net.ParseIP("192.168.1.1")
	assert.NotNil(t, ip)

	err = ipBlocker.BlockIP(ctx, ip)
	assert.NoError(t, err)

	blocked, err := ipBlocker.IsBlocked(ctx, ip)
	assert.NoError(t, err)
	assert.True(t, blocked, "IP should be blocked after BlockIP")

	ips, err := ipBlocker.GetBlockedIPs(ctx)
	assert.NoError(t, err)
	assert.Len(t, ips, 1)

	// Unknown IP should not be blocked.
	other := net.ParseIP("10.0.0.5")
	blocked, err = ipBlocker.IsBlocked(ctx, other)
	assert.NoError(t, err)
	assert.False(t, blocked)

	// Unblocking restores the state.
	err = ipBlocker.UnblockIP(ctx, ip)
	assert.NoError(t, err)

	blocked, err = ipBlocker.IsBlocked(ctx, ip)
	assert.NoError(t, err)
	assert.False(t, blocked, "IP should be unblocked after UnblockIP")
}

func TestIPBlockerInvalidInput(t *testing.T) {
	ipBlocker, err := NewIPBlocker(IPBlockingParams{})
	assert.NoError(t, err)

	ctx := context.Background()
	assert.Error(t, ipBlocker.BlockIP(ctx, nil))
	assert.Error(t, ipBlocker.UnblockIP(ctx, nil))

	_, err = ipBlocker.IsBlocked(ctx, nil)
	assert.Error(t, err)
}

func TestNetworkBlockerNoop(t *testing.T) {
	networkBlocker, err := NewSystemNetworkBlocker()
	assert.NoError(t, err)

	ctx := context.Background()
	ip := net.ParseIP("203.0.113.7")
	// Noop implementation must accept valid IPs without error.
	assert.NoError(t, networkBlocker.BlockIP(ctx, ip))
	assert.NoError(t, networkBlocker.UnblockIP(ctx, ip))

	blocked, err := networkBlocker.IsBlocked(ctx, ip)
	assert.NoError(t, err)
	assert.False(t, blocked)
}
