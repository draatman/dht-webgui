// Package tracker implements a BitTorrent tracker client supporting UDP
// trackers (BEP 15) and HTTP/HTTPS trackers (BEP 3 announce, BEP 48 scrape).
//
// It is used to scrape seed/leech/completed counts, to query peers for torrents
// where DHT is disabled, and to feed tracker-discovered peer IPs into the live
// event bus.
package tracker

import (
	"net/url"
	"strings"
)

// Scheme identifies the transport used by a tracker.
type Scheme string

const (
	SchemeUDP   Scheme = "udp"
	SchemeHTTP  Scheme = "http"
	SchemeHTTPS Scheme = "https"
)

// ParseScheme returns the scheme of a tracker URL, or "" when unsupported.
func ParseScheme(rawURL string) Scheme {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}

	switch strings.ToLower(u.Scheme) {
	case "udp":
		return SchemeUDP
	case "http":
		return SchemeHTTP
	case "https":
		return SchemeHTTPS
	default:
		return ""
	}
}

// ValidTrackerURL reports whether the URL looks like a supported tracker URL.
func ValidTrackerURL(rawURL string) bool {
	if ParseScheme(rawURL) == "" {
		return false
	}

	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}

	return u.Host != ""
}

// Peer is a peer returned by a scrape/announce.
type Peer struct {
	IP   string `json:"ip"`
	Port uint16 `json:"port"`
	// Seed is true only when the peer is known to be a seeder. Compact tracker
	// responses do not report this, so false may also mean unknown.
	Seed bool `json:"seed"`
}

// ScrapeResult is the outcome of scraping one infohash from one tracker.
type ScrapeResult struct {
	Complete uint32 `json:"complete"`
	// Incomplete is the number of leechers.
	Incomplete uint32 `json:"incomplete"`
	// Downloaded is the number of completed downloads.
	Downloaded uint32 `json:"downloaded"`
	// Peers is populated by announce calls, empty for pure scrapes.
	Peers []Peer `json:"peers,omitempty"`
}

// Error kinds so the UI can classify failures.
var (
	ErrUnsupportedScheme = errString("unsupported tracker scheme")
	ErrTrackerFailure    = errString("tracker reported failure")
	ErrInvalidResponse   = errString("invalid tracker response")
)

type errString string

func (e errString) Error() string { return string(e) }
