package blocking

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/stretchr/testify/assert"
)

func TestIPBlocking(t *testing.T) {
	// Create a mock IP blocker
	ipBlocker, err := NewIPBlocker(IPBlockingParams{})
	assert.NoError(t, err)
	
	// Test blocking an IP
	ctx := context.Background()
	ip := net.ParseIP("192.168.1.1")
	assert.NotNil(t, ip)
	
	err = ipBlocker.BlockIP(ctx, ip)
	assert.NoError(t, err)
	
	fmt.Println("IP blocking test completed successfully")
}

func TestNetworkBlocking(t *testing.T) {
	// Create a mock network blocker
	networkBlocker, err := NewSystemNetworkBlocker()
	assert.NoError(t, err)
	
	// Test that it can be created
	assert.NotNil(t, networkBlocker)
	
	fmt.Println("Network blocking test completed successfully")
}

func TestTorrentBlocking(t *testing.T) {
	// Create a mock manager
	manager, err := NewManagerForTest()
	assert.NoError(t, err)
	
	// Test blocking a torrent hash
	ctx := context.Background()
	hash, err := protocol.NewID("a1b2c3d4e5f67890123456789012345678901234")
	assert.NoError(t, err)
	
	err = manager.Block(ctx, []protocol.ID{hash}, true)
	assert.NoError(t, err)
	
	fmt.Println("Torrent blocking test completed successfully")
}