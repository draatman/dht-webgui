package tracker

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
)

// scrape scrapes a single infohash from a UDP tracker.
func (c *udpClient) scrape(ctx context.Context, trackerURL string, infohash [20]byte) (ScrapeResult, error) {
	conn, err := c.dial(ctx, trackerURL)
	if err != nil {
		return ScrapeResult{}, err
	}
	defer conn.Close()

	connID, err := c.connect(ctx, conn)
	if err != nil {
		return ScrapeResult{}, err
	}

	txID, err := randomUint32()
	if err != nil {
		return ScrapeResult{}, err
	}

	req := make([]byte, 8+4+4+20)
	binary.BigEndian.PutUint64(req[0:8], uint64(connID))
	binary.BigEndian.PutUint32(req[8:12], udpActionScrape)
	binary.BigEndian.PutUint32(req[12:16], txID)
	copy(req[16:36], infohash[:])

	if err := c.send(ctx, conn, req); err != nil {
		return ScrapeResult{}, err
	}

	resp := make([]byte, 2048)
	n, err := c.recv(ctx, conn, resp)
	if err != nil {
		return ScrapeResult{}, err
	}

	if n < 8 {
		return ScrapeResult{}, ErrInvalidResponse
	}

	action := binary.BigEndian.Uint32(resp[0:4])
	if action == udpActionError {
		return ScrapeResult{}, fmt.Errorf("%w: %s", ErrTrackerFailure, string(resp[8:n]))
	}

	if action != udpActionScrape || binary.BigEndian.Uint32(resp[4:8]) != txID || n < 20 {
		return ScrapeResult{}, ErrInvalidResponse
	}

	return ScrapeResult{
		Complete:   binary.BigEndian.Uint32(resp[8:12]),
		Downloaded: binary.BigEndian.Uint32(resp[12:16]),
		Incomplete: binary.BigEndian.Uint32(resp[16:20]),
	}, nil
}

// announce announces to a UDP tracker and returns the peer list.
func (c *udpClient) announce(
	ctx context.Context,
	trackerURL string,
	infohash [20]byte,
	peerID [20]byte,
	port uint16,
	numWant int,
) (ScrapeResult, error) {
	conn, err := c.dial(ctx, trackerURL)
	if err != nil {
		return ScrapeResult{}, err
	}
	defer conn.Close()

	connID, err := c.connect(ctx, conn)
	if err != nil {
		return ScrapeResult{}, err
	}

	txID, err := randomUint32()
	if err != nil {
		return ScrapeResult{}, err
	}

	req := make([]byte, 98)
	binary.BigEndian.PutUint64(req[0:8], uint64(connID))
	binary.BigEndian.PutUint32(req[8:12], udpActionAnnounce)
	binary.BigEndian.PutUint32(req[12:16], txID)
	copy(req[16:36], infohash[:])
	copy(req[36:56], peerID[:])
	// Match HTTP announces: the passive observer does not claim to be a seed.
	binary.BigEndian.PutUint64(req[64:72], 1)
	binary.BigEndian.PutUint32(req[80:84], 2) // event: 2 = started
	binary.BigEndian.PutUint32(req[84:88], 0) // ip address
	binary.BigEndian.PutUint32(req[88:92], txID)
	binary.BigEndian.PutUint32(req[92:96], uint32(numWant))
	binary.BigEndian.PutUint16(req[96:98], port)

	if err := c.send(ctx, conn, req); err != nil {
		return ScrapeResult{}, err
	}

	resp := make([]byte, 4096)
	n, err := c.recv(ctx, conn, resp)
	if err != nil {
		return ScrapeResult{}, err
	}

	if n < 20 {
		return ScrapeResult{}, ErrInvalidResponse
	}

	action := binary.BigEndian.Uint32(resp[0:4])
	if action == udpActionError {
		return ScrapeResult{}, fmt.Errorf("%w: %s", ErrTrackerFailure, string(resp[8:n]))
	}

	if action != udpActionAnnounce || binary.BigEndian.Uint32(resp[4:8]) != txID {
		return ScrapeResult{}, ErrInvalidResponse
	}

	result := ScrapeResult{
		Incomplete: binary.BigEndian.Uint32(resp[12:16]),
		Complete:   binary.BigEndian.Uint32(resp[16:20]),
	}

	// Peers are 6 bytes each: 4 IPv4 + 2 port.
	for off := 20; off+6 <= n; off += 6 {
		ip := net.IPv4(resp[off], resp[off+1], resp[off+2], resp[off+3])
		peerPort := binary.BigEndian.Uint16(resp[off+4 : off+6])

		if peerPort == 0 {
			continue
		}

		result.Peers = append(result.Peers, Peer{IP: ip.String(), Port: peerPort})
	}

	return result, nil
}
