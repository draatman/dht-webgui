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

	if file, ok := parsed.Files[string(infohash[:])]; ok {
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

	peers, err := parseHTTPPeers(parsed.Peers)
	if err != nil {
		return ScrapeResult{}, err
	}

	result := ScrapeResult{
		Complete:   parsed.Complete,
		Incomplete: parsed.Incomplete,
		Peers:      peers,
	}

	return result, nil
}

// parseHTTPPeers decodes either compact peer lists or a list of dicts.
func parseHTTPPeers(raw bencode.Bytes) ([]Peer, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	if raw[0] != 'l' {
		var compact []byte
		if err := bencode.Unmarshal(raw, &compact); err != nil {
			return nil, fmt.Errorf("%w: invalid compact peers: %v", ErrInvalidResponse, err)
		}
		if len(compact)%6 != 0 {
			return nil, fmt.Errorf("%w: invalid compact peers length", ErrInvalidResponse)
		}
		peers := make([]Peer, 0, len(compact)/6)
		for off := 0; off < len(compact); off += 6 {
			port := binary.BigEndian.Uint16(compact[off+4 : off+6])
			if port == 0 {
				continue
			}
			ip := fmt.Sprintf("%d.%d.%d.%d", compact[off], compact[off+1], compact[off+2], compact[off+3])
			peers = append(peers, Peer{IP: ip, Port: port})
		}
		return peers, nil
	}

	var list []struct {
		IP   string `bencode:"ip"`
		Port uint16 `bencode:"port"`
	}

	if err := bencode.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("%w: invalid peer list: %v", ErrInvalidResponse, err)
	}

	peers := make([]Peer, 0, len(list))
	for _, p := range list {
		if p.Port == 0 {
			continue
		}

		peers = append(peers, Peer{IP: p.IP, Port: p.Port})
	}

	return peers, nil
}
