package client

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/dht"
	"go.uber.org/zap"
)

type clientLogger struct {
	client Client
	logger *zap.SugaredLogger
}

func (l clientLogger) Ping(ctx context.Context, addr netip.AddrPort) (PingResult, error) {
	start := time.Now()
	res, err := l.client.Ping(ctx, addr)
	l.log(dht.QPing, addr, start, err)

	return res, err
}

func (l clientLogger) FindNode(ctx context.Context, addr netip.AddrPort, target dht.ID) (FindNodeResult, error) {
	start := time.Now()
	res, err := l.client.FindNode(ctx, addr, target)
	l.log(dht.QFindNode, addr, start, err)

	return res, err
}

func (l clientLogger) GetPeers(ctx context.Context, addr netip.AddrPort, infoHash dht.ID) (GetPeersResult, error) {
	start := time.Now()
	res, err := l.client.GetPeers(ctx, addr, infoHash)
	l.log(dht.QGetPeers, addr, start, err)

	return res, err
}

func (l clientLogger) GetPeersScrape(
	ctx context.Context,
	addr netip.AddrPort,
	infoHash dht.ID,
) (GetPeersScrapeResult, error) {
	start := time.Now()
	res, err := l.client.GetPeersScrape(ctx, addr, infoHash)
	l.log(dht.QGetPeers+":scrape", addr, start, err)

	return res, err
}

func (l clientLogger) SampleInfoHashes(
	ctx context.Context,
	addr netip.AddrPort,
	target dht.ID,
) (SampleInfoHashesResult, error) {
	start := time.Now()
	res, err := l.client.SampleInfoHashes(ctx, addr, target)
	l.log(dht.QSampleInfohashes, addr, start, err)

	return res, err
}

func (l clientLogger) log(query string, addr netip.AddrPort, start time.Time, err error) {
	if err == nil {
		l.logger.Debugw(query, "addr", addr, "duration", time.Since(start))
	} else {
		l.logger.Debugw(fmt.Sprintf("%s failed", query), "addr", addr, "duration", time.Since(start), "error", err)
	}
}

// clientEvents publishes outbound DHT queries to the live event bus.
type clientEvents struct {
	client Client
	events events.Bus
}

func (c clientEvents) publish(query string, addr netip.AddrPort, infoHash dht.ID, err error) {
	conn := events.Connection{
		Time:      time.Now().UnixMilli(),
		Event:     outboundEventName(query),
		Direction: events.DirectionOut,
		Source:    events.SourceDHT,
		Protocol:  "udp",
		IP:        addr.Addr().String(),
		Port:      addr.Port(),
	}

	if infoHash != [20]byte{} {
		conn.InfoHash = infoHash.String()
	}

	if err != nil {
		conn.Error = err.Error()
	}

	c.events.PublishConnection(conn)
}

func (c clientEvents) Ping(ctx context.Context, addr netip.AddrPort) (PingResult, error) {
	res, err := c.client.Ping(ctx, addr)
	c.publish(dht.QPing, addr, dht.ID{}, err)

	return res, err
}

func (c clientEvents) FindNode(ctx context.Context, addr netip.AddrPort, target dht.ID) (FindNodeResult, error) {
	res, err := c.client.FindNode(ctx, addr, target)
	c.publish(dht.QFindNode, addr, dht.ID{}, err)

	return res, err
}

func (c clientEvents) GetPeers(ctx context.Context, addr netip.AddrPort, infoHash dht.ID) (GetPeersResult, error) {
	res, err := c.client.GetPeers(ctx, addr, infoHash)
	c.publish(dht.QGetPeers, addr, infoHash, err)

	return res, err
}

func (c clientEvents) GetPeersScrape(
	ctx context.Context,
	addr netip.AddrPort,
	infoHash dht.ID,
) (GetPeersScrapeResult, error) {
	res, err := c.client.GetPeersScrape(ctx, addr, infoHash)
	c.publish(dht.QGetPeers, addr, infoHash, err)

	return res, err
}

func (c clientEvents) SampleInfoHashes(
	ctx context.Context,
	addr netip.AddrPort,
	target dht.ID,
) (SampleInfoHashesResult, error) {
	res, err := c.client.SampleInfoHashes(ctx, addr, target)
	c.publish(dht.QSampleInfohashes, addr, dht.ID{}, err)

	return res, err
}

func outboundEventName(query string) string {
	switch query {
	case dht.QPing:
		return events.EventDHTPing
	case dht.QFindNode:
		return events.EventDHTFindNode
	case dht.QGetPeers:
		return events.EventDHTGetPeers
	case dht.QSampleInfohashes:
		return events.EventDHTSampleInfohashes
	default:
		return events.EventDHTIncoming
	}
}
