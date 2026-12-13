package tracker

// Config controls the tracker manager.
type Config struct {
	// Enabled turns the periodic scrape loop on.
	Enabled bool
	// ScrapeInterval is how often enabled trackers are scraped.
	ScrapeInterval string
	// RequestTimeout bounds each tracker request.
	RequestTimeout string
	// MaxConcurrent bounds parallel tracker requests.
	MaxConcurrent int
	// TorrentsPerCycle limits how many torrents are scraped each cycle.
	TorrentsPerCycle int
	// AnnouncePort is advertised to trackers for announce calls.
	AnnouncePort uint16
	// DefaultTrackers are seeded into the tracker list on first run.
	DefaultTrackers []string
}

func NewDefaultConfig() Config {
	return Config{
		Enabled:          true,
		ScrapeInterval:   "60m",
		RequestTimeout:   "10s",
		MaxConcurrent:    8,
		TorrentsPerCycle: 200,
		AnnouncePort:     3334,
		// A handful of well-known public, still-operating trackers used as a
		// starting point. Users can remove or extend these in the UI.
		DefaultTrackers: []string{
			"udp://tracker.opentrackr.org:1337/announce",
			"udp://open.demonii.com:1337/announce",
			"udp://tracker.torrent.eu.org:451/announce",
			"udp://exodus.desync.com:6969/announce",
			"udp://tracker.openbittorrent.com:6969/announce",
			"http://tracker.openbittorrent.com:80/announce",
		},
	}
}
