package tracker

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/anacrolix/torrent/bencode"
)

const httpUserAgent = "bitmagnet-inspector/1.0"

// httpClient talks to HTTP/HTTPS trackers (BEP 3 announce, BEP 48 scrape).
type httpClient struct {
	client *http.Client
}

func newHTTPClient(timeout time.Duration) *httpClient {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	return &httpClient{client: &http.Client{Timeout: timeout}}
}

// scrapeURL derives the BEP 48 scrape URL from an announce URL.
func scrapeURL(announceURL string, infohash [20]byte) (string, error) {
	u, err := url.Parse(announceURL)
	if err != nil {
		return "", err
	}

	segments := u.Path
	lastSlash := -1

	for i := len(segments) - 1; i >= 0; i-- {
		if segments[i] == '/' {
			lastSlash = i
			break
		}
	}

	if lastSlash == -1 {
		return "", ErrInvalidResponse
	}

	last := segments[lastSlash+1:]

	if len(last) < len("announce") || last[:len("announce")] != "announce" {
		return "", ErrInvalidResponse
	}

	// announce -> scrape
	u.Path = segments[:lastSlash+1] + "scrape" + last[len("announce"):]
	query := u.Query()
	query.Set("info_hash", string(infohash[:]))
	u.RawQuery = query.Encode()

	return u.String(), nil
}

type scrapeResponse struct {
	Files map[string]struct {
		Complete   uint32 `bencode:"complete"`
		Incomplete uint32 `bencode:"incomplete"`
		Downloaded uint32 `bencode:"downloaded"`
	} `bencode:"files"`
	FailureReason string `bencode:"failure reason"`
}

func (c *httpClient) scrape(ctx context.Context, announceURL string, infohash [20]byte) (ScrapeResult, error) {
	target, err := scrapeURL(announceURL, infohash)
	if err != nil {
		return ScrapeResult{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return ScrapeResult{}, err
	}

	req.Header.Set("User-Agent", httpUserAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return ScrapeResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ScrapeResult{}, err
	}

	var parsed scrapeResponse
	if err := bencode.Unmarshal(body, &parsed); err != nil {
		return ScrapeResult{}, fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}

	if parsed.FailureReason != "" {
		return ScrapeResult{}, fmt.Errorf("%w: %s", ErrTrackerFailure, parsed.FailureReason)
	}

	for _, file := range parsed.Files {
		return ScrapeResult{
			Complete:   file.Complete,
			Incomplete: file.Incomplete,
			Downloaded: file.Downloaded,
		}, nil
	}

	return ScrapeResult{}, ErrInvalidResponse
}

type announceResponse struct {
	Interval      int    `bencode:"interval"`
	FailureReason string `bencode:"failure reason"`
	// Peers may be a compact string or a list of dicts.
	Peers      bencode.Bytes `bencode:"peers"`
	Complete   uint32        `bencode:"complete"`
	Incomplete uint32        `bencode:"incomplete"`
}

func (c *httpClient) announce(
	ctx context.Context,
	announceURL string,
	infohash [20]byte,
	peerID [20]byte,
	port uint16,
	numWant int,
) (ScrapeResult, error) {
	u, err := url.Parse(announceURL)
	if err != nil {
		return ScrapeResult{}, err
	}

	q := u.Query()
	q.Set("info_hash", string(infohash[:]))
	q.Set("peer_id", string(peerID[:]))
	q.Set("port", fmt.Sprintf("%d", port))
	q.Set("uploaded", "0")
	q.Set("downloaded", "0")
	q.Set("left", "1")
	q.Set("compact", "1")
	q.Set("numwant", fmt.Sprintf("%d", numWant))
	q.Set("event", "started")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ScrapeResult{}, err
	}

	req.Header.Set("User-Agent", httpUserAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return ScrapeResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return ScrapeResult{}, err
	}

	var parsed announceResponse
	if err := bencode.Unmarshal(body, &parsed); err != nil {
		return ScrapeResult{}, fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}

	if parsed.FailureReason != "" {
		return ScrapeResult{}, fmt.Errorf("%w: %s", ErrTrackerFailure, parsed.FailureReason)
	}

	result := ScrapeResult{
		Complete:   parsed.Complete,
		Incomplete: parsed.Incomplete,
		Peers:      parseHTTPPeers(parsed.Peers),
	}

	return result, nil
}

// parseHTTPPeers decodes either compact peer lists or a list of dicts.
func parseHTTPPeers(raw bencode.Bytes) []Peer {
	if len(raw) == 0 {
		return nil
	}

	// Try compact first (6-byte IPv4 records).
	if len(raw)%6 == 0 {
		peers := make([]Peer, 0, len(raw)/6)
		valid := true

		for off := 0; off+6 <= len(raw); off += 6 {
			port := binary.BigEndian.Uint16(raw[off+4 : off+6])
			ip := fmt.Sprintf("%d.%d.%d.%d", raw[off], raw[off+1], raw[off+2], raw[off+3])

			if port == 0 {
				continue
			}

			peers = append(peers, Peer{IP: ip, Port: port})
		}

		if valid {
			return peers
		}
	}

	// Fall back to a list of {ip, port} dictionaries.
	var list []struct {
		IP   string `bencode:"ip"`
		Port uint16 `bencode:"port"`
	}

	if err := bencode.Unmarshal(raw, &list); err != nil {
		return nil
	}

	peers := make([]Peer, 0, len(list))
	for _, p := range list {
		if p.Port == 0 {
			continue
		}

		peers = append(peers, Peer{IP: p.IP, Port: p.Port})
	}

	return peers
}
