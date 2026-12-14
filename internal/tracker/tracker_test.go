package tracker

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"gorm.io/gorm"
)

func TestUDPAnnounceDoesNotClaimSeeding(t *testing.T) {
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if err := server.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	requestLeft := make(chan uint64, 1)
	serverErr := make(chan error, 1)
	go func() {
		buf := make([]byte, 1024)
		n, addr, err := server.ReadFrom(buf)
		if err != nil || n != 16 {
			serverErr <- fmt.Errorf("connect request: %d bytes: %v", n, err)
			return
		}
		response := make([]byte, 16)
		binary.BigEndian.PutUint32(response[4:8], binary.BigEndian.Uint32(buf[12:16]))
		binary.BigEndian.PutUint64(response[8:16], 42)
		if _, err := server.WriteTo(response, addr); err != nil {
			serverErr <- err
			return
		}
		n, addr, err = server.ReadFrom(buf)
		if err != nil || n != 98 {
			serverErr <- fmt.Errorf("announce request: %d bytes: %v", n, err)
			return
		}
		requestLeft <- binary.BigEndian.Uint64(buf[64:72])
		response = make([]byte, 26)
		binary.BigEndian.PutUint32(response[0:4], udpActionAnnounce)
		binary.BigEndian.PutUint32(response[4:8], binary.BigEndian.Uint32(buf[12:16]))
		copy(response[20:], []byte{1, 2, 3, 4, 0x1f, 0x90})
		_, err = server.WriteTo(response, addr)
		serverErr <- err
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := newUDPClient(time.Second).announce(ctx, "udp://"+server.LocalAddr().String(), [20]byte{}, [20]byte{}, 3334, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
	if left := <-requestLeft; left == 0 {
		t.Error("passive observer announced itself as a seeder")
	}
	if len(result.Peers) != 1 || result.Peers[0].Seed {
		t.Fatalf("tracker did not identify peer as a seeder: %+v", result.Peers)
	}
}

func TestPersistScrapeReturnsDatabaseFailure(t *testing.T) {
	want := errors.New("database unavailable")
	m := &manager{db: lazy.New(func() (*gorm.DB, error) { return nil, want })}
	if err := m.persistScrape("0123456789abcdef0123456789abcdef01234567", TorrentTrackerScrape{}); !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestScrapeURLPreservesTrackerQuery(t *testing.T) {
	var hash [20]byte
	hash[0] = 0xff
	target, err := scrapeURL("https://tracker.example/announce?passkey=secret&info_hash=old", hash)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Path != "/scrape" || parsed.Query().Get("passkey") != "secret" ||
		parsed.Query().Get("info_hash") != string(hash[:]) {
		t.Fatalf("unexpected scrape URL %q", target)
	}
}

func TestValidTrackerURL(t *testing.T) {
	cases := map[string]bool{
		"udp://tracker.opentrackr.org:1337/announce": true,
		"http://tracker.example.com/announce":        true,
		"https://tracker.example.com/a/announce":     true,
		"wss://nope.example.com/announce":            false,
		"not a url":                                  false,
		"":                                           false,
		"udp://":                                     false,
		"ftp://tracker.example.com/announce":         false,
	}

	for url, want := range cases {
		if got := ValidTrackerURL(url); got != want {
			t.Errorf("ValidTrackerURL(%q) = %v, want %v", url, got, want)
		}
	}
}

func TestParseScheme(t *testing.T) {
	cases := map[string]Scheme{
		"udp://x:1/announce":    SchemeUDP,
		"http://x/announce":     SchemeHTTP,
		"https://x/announce":    SchemeHTTPS,
		"HTTP://x/announce":     SchemeHTTP,
		"magnet:?xt=urn:btih:x": "",
	}

	for url, want := range cases {
		if got := ParseScheme(url); got != want {
			t.Errorf("ParseScheme(%q) = %q, want %q", url, got, want)
		}
	}
}

func TestScrapeURLDerivation(t *testing.T) {
	var ih [20]byte
	copy(ih[:], []byte("abcdefghijklmnopqrst"))

	got, err := scrapeURL("http://tracker.example.com/announce", ih)
	if err != nil {
		t.Fatalf("scrapeURL error: %v", err)
	}

	parsed, err := url.Parse(got)
	if err != nil || parsed.Path != "/scrape" {
		t.Errorf("scrapeURL = %q, want path /scrape (error %v)", got, err)
	}

	if _, err := scrapeURL("http://tracker.example.com/foo", ih); err == nil {
		t.Errorf("expected error for non-announce URL")
	}
}

func TestParseHTTPPeersCompact(t *testing.T) {
	// Two compact IPv4 peers: 1.2.3.4:8080 and 5.6.7.8:9090
	raw := []byte{
		1, 2, 3, 4, 0x1f, 0x90,
		5, 6, 7, 8, 0x23, 0x82,
	}

	encoded, err := bencode.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	peers, err := parseHTTPPeers(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(peers) != 2 {
		t.Fatalf("got %d peers, want 2", len(peers))
	}

	if peers[0].IP != "1.2.3.4" || peers[0].Port != 8080 {
		t.Errorf("peer[0] = %+v", peers[0])
	}

	if peers[1].IP != "5.6.7.8" || peers[1].Port != 9090 {
		t.Errorf("peer[1] = %+v", peers[1])
	}
}

type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestHTTPAnnounceDecodesPeers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		peers any
	}{
		{"compact", []byte{1, 2, 3, 4, 0x1f, 0x90}},
		{"dictionary", []map[string]any{{"ip": "1.2.3.4", "port": 8080}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := bencode.Marshal(map[string]any{"interval": 60, "peers": tc.peers})
			if err != nil {
				t.Fatal(err)
			}
			client := newHTTPClient(time.Second)
			client.client.Transport = testRoundTripper(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}, nil
			})
			result, err := client.announce(context.Background(), "http://tracker.example/announce", [20]byte{}, [20]byte{}, 3334, 10)
			if err != nil || len(result.Peers) != 1 || result.Peers[0] != (Peer{IP: "1.2.3.4", Port: 8080}) {
				t.Fatalf("got peers %+v, error %v", result.Peers, err)
			}
		})
	}
}

func TestParseHTTPPeersRejectsMalformedCompact(t *testing.T) {
	raw, err := bencode.Marshal([]byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseHTTPPeers(raw); !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("got %v, want invalid response", err)
	}
}

func TestHTTPScrapeRejectsUnrequestedHash(t *testing.T) {
	body, err := bencode.Marshal(map[string]any{
		"files": map[string]any{"another hash": map[string]any{"complete": 7}},
	})
	if err != nil {
		t.Fatal(err)
	}
	client := newHTTPClient(time.Second)
	client.client.Transport = testRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}, nil
	})
	_, err = client.scrape(context.Background(), "http://tracker.example/announce", [20]byte{})
	if !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("got %v, want invalid response", err)
	}
}

func TestDecodeInfoHash(t *testing.T) {
	hash := "0123456789abcdef0123456789abcdef01234567"

	raw, err := decodeInfoHash(hash)
	if err != nil {
		t.Fatalf("decodeInfoHash: %v", err)
	}

	if len(raw) != 20 {
		t.Errorf("got %d bytes, want 20", len(raw))
	}

	if _, err := decodeInfoHash("zz"); err == nil {
		t.Errorf("expected error for invalid hash")
	}
}

func TestRandomPeerID(t *testing.T) {
	id := randomPeerID()
	if string(id[:8]) != "-GT0001-" {
		t.Errorf("unexpected peer id prefix %q", string(id[:8]))
	}
}
