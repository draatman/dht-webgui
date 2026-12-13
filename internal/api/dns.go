package api

import (
	"context"
	"net"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
)

// resolveReverseDNS looks up the PTR record for an IP and caches it on the bus.
func (h *handlers) resolveReverseDNS(ip string) {
	resolver := net.Resolver{}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	names, err := resolver.LookupAddr(ctx, ip)
	if err != nil || len(names) == 0 {
		return
	}

	if setter, ok := h.events.(interface{ SetReverseDNS(string, string) }); ok {
		setter.SetReverseDNS(ip, names[0])
	}
}

var _ = events.SourceDHT
