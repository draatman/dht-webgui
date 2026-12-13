package metainforequester

import (
	"context"
	"net/netip"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"go.uber.org/zap"
)

type requestLogger struct {
	logger    *zap.SugaredLogger
	requester Requester
}

func (r requestLogger) Request(ctx context.Context, infoHash protocol.ID, addr netip.AddrPort) (Response, error) {
	start := time.Now()
	resp, err := r.requester.Request(ctx, infoHash, addr)
	keyValues := []interface{}{
		"infoHash", infoHash,
		"addr", addr,
		"duration", time.Since(start),
	}
	message := "request"

	if err != nil {
		keyValues = append(keyValues, "error", err)
		message += " failed"
	} else {
		keyValues = append(keyValues,
			"peerId", resp.PeerID,
			"torrentName", resp.Info.BestName(),
		)
	}

	r.logger.Debugw(message, keyValues...)

	return resp, err
}

// requestEvents publishes BEP 9 metadata fetch outcomes to the live event bus.
type requestEvents struct {
	requester Requester
	events    events.Bus
}

func (r requestEvents) Request(ctx context.Context, infoHash protocol.ID, addr netip.AddrPort) (Response, error) {
	resp, err := r.requester.Request(ctx, infoHash, addr)

	if r.events != nil {
		conn := events.Connection{
			Time:      time.Now().UnixMilli(),
			Direction: events.DirectionOut,
			Source:    events.SourceDHT,
			Protocol:  "tcp",
			IP:        addr.Addr().String(),
			Port:      addr.Port(),
			InfoHash:  infoHash.String(),
		}

		if err != nil {
			conn.Event = events.EventMetadataFailure
			conn.Error = err.Error()
		} else {
			conn.Event = events.EventMetadataSuccess
			conn.TorrentName = resp.Info.BestName()
		}

		r.events.PublishConnection(conn)
	}

	return resp, err
}
