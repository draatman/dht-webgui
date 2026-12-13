package responder

import (
	"context"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/dht"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/dht/ktable"
)

// responderNodeDiscovery attempts to add nodes from incoming requests to the discovered nodes channel,
// and publishes each inbound DHT query to the live event bus (honeypot capture).
type responderNodeDiscovery struct {
	responder       Responder
	discoveredNodes chan<- ktable.Node
	events          events.Bus
}

func (r responderNodeDiscovery) Respond(ctx context.Context, msg dht.RecvMsg) (dht.Return, error) {
	ret, err := r.responder.Respond(ctx, msg)

	if r.events != nil {
		r.events.PublishConnection(inboundConnection(msg, err))
	}

	if err == nil {
		go func() {
			// wait for up to a second
			cancelCtx, cancel := context.WithTimeout(ctx, time.Second)
			defer cancel()
			select {
			case <-cancelCtx.Done():
			case r.discoveredNodes <- ktable.NewNode(msg.Msg.A.ID, msg.From):
			}
		}()
	}

	return ret, err
}

// inboundConnection maps an inbound DHT query onto a live connection event.
func inboundConnection(msg dht.RecvMsg, err error) events.Connection {
	conn := events.Connection{
		Time:      time.Now().UnixMilli(),
		Event:     inboundEventName(msg.Msg.Q),
		Direction: events.DirectionIn,
		Source:    events.SourceDHT,
		Protocol:  "udp",
		IP:        msg.From.Addr().String(),
		Port:      msg.From.Port(),
	}

	if msg.Msg.A != nil {
		conn.NodeID = msg.Msg.A.ID.String()

		if len(msg.Msg.A.InfoHash) > 0 && msg.Msg.A.InfoHash != [20]byte{} {
			conn.InfoHash = msg.Msg.A.InfoHash.String()
		}
	}

	if msg.Msg.Q == dht.QAnnouncePeer {
		conn.Port = msg.AnnouncePort()
	}

	if err != nil {
		conn.Error = err.Error()
	}

	return conn
}

func inboundEventName(q string) string {
	switch q {
	case dht.QPing:
		return events.EventDHTPing
	case dht.QFindNode:
		return events.EventDHTFindNode
	case dht.QGetPeers:
		return events.EventDHTGetPeers
	case dht.QAnnouncePeer:
		return events.EventDHTAnnouncePeer
	case dht.QSampleInfohashes:
		return events.EventDHTSampleInfohashes
	default:
		return events.EventDHTIncoming
	}
}

