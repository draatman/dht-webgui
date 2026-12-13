package tracker

import (
	"time"
)

// Tracker is a configured tracker endpoint.
type Tracker struct {
	ID     int64  `json:"id"`
	URL    string `json:"url"`
	Scheme string `json:"scheme"`
	// Status is "enabled" or "disabled".
	Status string `json:"status"`
	// Origin is "custom" or "imported".
	Origin string `json:"origin"`
	Label  string `json:"label,omitempty"`
	// LastScrapedAt is a unix-ms timestamp, 0 if never scraped.
	LastScrapedAt int64  `json:"lastScrapedAt,omitempty"`
	LastError     string `json:"lastError,omitempty"`
	CreatedAt     int64  `json:"createdAt"`
	UpdatedAt     int64  `json:"updatedAt"`
	// Stats aggregated from tracker_scrapes.
	ScrapeCount  int `json:"scrapeCount"`
	TorrentCount int `json:"torrentCount"`
	// Healthy is derived from LastError being empty and recent success.
	Healthy bool `json:"healthy"`
}

// TorrentTrackerScrape is the per-tracker scrape data shown in the file
// inspector / torrent detail.
type TorrentTrackerScrape struct {
	TrackerID  int64  `json:"trackerId"`
	URL        string `json:"url"`
	Label      string `json:"label,omitempty"`
	Seeders    int    `json:"seeders"`
	Leechers   int    `json:"leechers"`
	Completed  int    `json:"completed"`
	PeersFound int    `json:"peersFound"`
	Error      string `json:"error,omitempty"`
	ScrapedAt  int64  `json:"scrapedAt"`
}

// TrackerStats is the aggregate panel shown on the Trackers & GeoIP tab.
type TrackerStats struct {
	Total      int `json:"total"`
	Enabled    int `json:"enabled"`
	Disabled   int `json:"disabled"`
	Healthy    int `json:"healthy"`
	WithErrors int `json:"withErrors"`
	// ScrapesLastHour is the number of scrape results in the last hour.
	ScrapesLastHour int `json:"scrapesLastHour"`
	// ByScheme maps udp/http/https -> count.
	ByScheme  map[string]int `json:"byScheme"`
	UpdatedAt int64          `json:"updatedAt"`
}

// Manager is the tracker subsystem consumed by the rest of the app.
type Manager interface {
	// List returns all configured trackers.
	List() ([]Tracker, error)
	// Add creates a tracker (idempotent on URL) and returns it.
	Add(rawURL, label string) (Tracker, error)
	// Import adds many tracker URLs, reporting how many were added/skipped.
	Import(urls []string, origin string) (added int, skipped int, err error)
	// Update changes the label and/or status of a tracker.
	Update(id int64, label, status *string) (Tracker, error)
	// Delete removes a tracker by id.
	Delete(id int64) error
	// ImportFromTorrents parses stored .torrent files and registers trackers.
	ImportFromTorrents() (added int, err error)
	// Stats returns the aggregate tracker statistics.
	Stats() (TrackerStats, error)
	// Scrape scrapes a single infohash against all enabled trackers.
	Scrape(infoHash string) ([]TorrentTrackerScrape, error)
	// TorrentTrackers returns per-tracker scrape stats for one torrent.
	TorrentTrackers(infoHash string) ([]TorrentTrackerScrape, error)
	// Peers queries enabled trackers for peers of an infohash and publishes
	// them to the event bus.
	Peers(infoHash string) ([]Peer, error)
	// Start begins the periodic scrape loop.
	Start()
	// Stop halts the periodic scrape loop.
	Stop()
}

// numberOr converts a nullable DB value into an int.
func numberOr(v *int, fallback int) int {
	if v == nil {
		return fallback
	}

	return *v
}

func unixMs(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}

	return t.UnixMilli()
}
