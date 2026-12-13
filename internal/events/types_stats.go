package events

// LogEntry is a captured log line for the Live Log tab.
type LogEntry struct {
	ID int64 `json:"id"`
	// Time is the unix millisecond timestamp.
	Time int64 `json:"time"`
	// Level is "debug", "info", "warn", "error", ...
	Level string `json:"level"`
	// Logger is the zap logger name (e.g. "dht_crawler").
	Logger string `json:"logger"`
	// Message is the log message.
	Message string `json:"message"`
	// Fields are additional structured fields.
	Fields map[string]any `json:"fields,omitempty"`
	// Event is set for synthetic packet/event entries so the UI can colour
	// them; empty for ordinary log lines.
	Event string `json:"event,omitempty"`
	// IP / InfoHash / Protocol make packet entries filterable.
	IP       string `json:"ip,omitempty"`
	InfoHash string `json:"infoHash,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

// IPStats aggregates everything known about a single remote IP.
type IPStats struct {
	IP string `json:"ip"`
	// Hits is the total number of observed events.
	Hits uint64 `json:"hits"`
	// Hits1m, Hits1h and Hits24h are rolling-window hit counts.
	Hits1m    uint64 `json:"hits1m"`
	Hits1h    uint64 `json:"hits1h"`
	Hits24h   uint64 `json:"hits24h"`
	FirstSeen int64  `json:"firstSeen"`
	LastSeen  int64  `json:"lastSeen"`
	// Events maps event name -> count.
	Events map[string]uint64 `json:"events"`
	// Ports maps remote port -> count.
	Ports map[uint16]uint64 `json:"ports"`
	// InfoHashes is a bounded list of recently associated infohashes.
	InfoHashes []string `json:"infoHashes"`
	// NodeIDs / PeerIDs are recently associated hex IDs.
	NodeIDs []string `json:"nodeIDs,omitempty"`
	PeerIDs []string `json:"peerIDs,omitempty"`
	// ReverseDNS is the cached PTR (may be empty until resolved).
	ReverseDNS string `json:"reverseDNS,omitempty"`
	// Last event context for the inspector header.
	LastEvent    string `json:"lastEvent,omitempty"`
	LastSource   string `json:"lastSource,omitempty"`
	LastProtocol string `json:"lastProtocol,omitempty"`
	LastPort     uint16 `json:"lastPort,omitempty"`
	LastDest     string `json:"lastDest,omitempty"`
}

// TorrentRef links an infohash to a display name for the inspector.
type TorrentRef struct {
	InfoHash string `json:"infoHash"`
	Name     string `json:"name"`
	Size     uint64 `json:"size"`
	Files    int    `json:"files"`
}

// CrawlMetrics is the "proof of crawl" snapshot shown in the UI.
type CrawlMetrics struct {
	// RoutingTableSize is the number of nodes known to the crawler k-table.
	RoutingTableSize int `json:"routingTableSize"`
	// KnownHashes is the number of infohashes in the k-table hash space.
	KnownHashes int `json:"knownHashes"`
	// PacketsPerSecond is DHT packets observed in the last second.
	PacketsPerSecond float64 `json:"packetsPerSecond"`
	// InfohashesPerMinute estimates newly observed infohashes over five minutes.
	InfohashesPerMinute float64 `json:"infohashesPerMinute"`
	// MetadataFetchPerMinute is successful BEP 9 fetches in the last minute.
	MetadataFetchPerMinute float64 `json:"metadataFetchPerMinute"`
	// MetadataFetchSuccessRatio is successes / (successes + failures) over 5m.
	MetadataFetchSuccessRatio float64 `json:"metadataFetchSuccessRatio"`
	// TotalConnections is the cumulative number of connection events.
	TotalConnections uint64 `json:"totalConnections"`
	// TotalInfohashes is an estimate of distinct infohashes seen since startup.
	TotalInfohashes uint64 `json:"totalInfohashes"`
	// TotalMetadataFetches is the cumulative number of successful fetches.
	TotalMetadataFetches uint64 `json:"totalMetadataFetches"`
	// TrackerPeers is the cumulative number of tracker-discovered peers.
	TrackerPeers uint64 `json:"trackerPeers"`
	// TrackedIPs is the number of IPs currently tracked in the stats store.
	TrackedIPs int `json:"trackedIPs"`
	// UptimeSeconds is the process uptime.
	UptimeSeconds int64 `json:"uptimeSeconds"`
}
