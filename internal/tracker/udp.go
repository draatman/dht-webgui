package tracker

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"time"
)

// The BEP 15 UDP tracker protocol magic connection ID.
const udpProtocolID = 0x41727101980

const (
	udpActionConnect  = 0
	udpActionAnnounce = 1
	udpActionScrape   = 2
	udpActionError    = 3
)

// udpClient talks BEP 15 to UDP trackers.
type udpClient struct {
	timeout time.Duration
}

func newUDPClient(timeout time.Duration) *udpClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &udpClient{timeout: timeout}
}

func randomUint32() (uint32, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1<<32))
	if err != nil {
		return 0, err
	}

	return uint32(n.Uint64()), nil
}

func (c *udpClient) dial(ctx context.Context, trackerURL string) (net.Conn, error) {
	u, err := url.Parse(trackerURL)
	if err != nil {
		return nil, err
	}

	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), "80")
	}

	d := net.Dialer{Timeout: c.timeout}

	return d.DialContext(ctx, "udp", host)
}

// connect performs the BEP 15 handshake and returns a connection ID.
func (c *udpClient) connect(ctx context.Context, conn net.Conn) (int64, error) {
	txID, err := randomUint32()
	if err != nil {
		return 0, err
	}

	req := make([]byte, 16)
	binary.BigEndian.PutUint64(req[0:8], udpProtocolID)
	binary.BigEndian.PutUint32(req[8:12], udpActionConnect)
	binary.BigEndian.PutUint32(req[12:16], txID)

	if err := c.send(ctx, conn, req); err != nil {
		return 0, err
	}

	resp := make([]byte, 2048)
	n, err := c.recv(ctx, conn, resp)
	if err != nil {
		return 0, err
	}

	if n < 16 {
		return 0, ErrInvalidResponse
	}

	action := binary.BigEndian.Uint32(resp[0:4])
	respTx := binary.BigEndian.Uint32(resp[4:8])

	if action == udpActionError {
		return 0, fmt.Errorf("%w: %s", ErrTrackerFailure, string(resp[8:n]))
	}

	if action != udpActionConnect || respTx != txID {
		return 0, ErrInvalidResponse
	}

	return int64(binary.BigEndian.Uint64(resp[8:16])), nil
}

func (c *udpClient) send(ctx context.Context, conn net.Conn, data []byte) error {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(c.timeout)
	}

	if err := conn.SetWriteDeadline(deadline); err != nil {
		return err
	}

	_, err := conn.Write(data)

	return err
}

func (c *udpClient) recv(ctx context.Context, conn net.Conn, buf []byte) (int, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(c.timeout)
	}

	if err := conn.SetReadDeadline(deadline); err != nil {
		return 0, err
	}

	return conn.Read(buf)
}
