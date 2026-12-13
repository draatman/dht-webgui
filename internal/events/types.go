// Package events provides an in-process event bus used to stream live DHT,
// tracker and metadata activity to the web UI, along with bounded ring buffers,
// per-IP hit statistics and crawl "proof" metrics.
package events

// Event names used for colour-coding in the UI. Keep these stable: the web UI
// matches on the prefix ("DHT:", "Tracker", "BEP 9").
const (
	EventDHTPing             = "DHT: ping"
	EventDHTFindNode         = "DHT: find_node"
	EventDHTGetPeers         = "DHT: get_peers"
	EventDHTAnnouncePeer     = "DHT: announce_peer"
	EventDHTSampleInfohashes = "DHT: sample_infohashes"
	EventDHTIncoming         = "DHT: incoming"
	EventMetadataFetch       = "BEP 9 metadata_fetch"
	EventTrackerPeer         = "Tracker peer"
	EventTrackerScrape       = "Tracker scrape"
	EventTrackerAnnounce     = "Tracker announce"
	EventTorrentDiscovered   = "Torrent discovered"
	EventMetadataSuccess     = "BEP 9 metadata_fetch: success"
	EventMetadataFailure     = "BEP 9 metadata_fetch: failure"
)

// Direction values.
const (
	DirectionIn  = "in"
	DirectionOut = "out"
)

// Source values.
const (
	SourceDHT     = "dht"
	SourceTracker = "tracker"
)

// Connection is a single observed DHT or tracker interaction.
type Connection struct {
	ID uint64 `json:"id"`
	// Time is the unix millisecond timestamp of the event.
	Time int64 `json:"time"`
	// Event is the human-readable event name (see the Event constants).
	Event string `json:"event"`
	// Direction is "in" (peer -> us) or "out" (us -> peer).
	Direction string `json:"direction"`
	// Source is "dht" or "tracker".
	Source string `json:"source"`
	// Protocol is "udp", "tcp", "http" or "https".
	Protocol string `json:"protocol"`
	// IP and Port are the remote peer.
	IP   string `json:"ip"`
	Port uint16 `json:"port"`
	// DestIP and DestPort describe the local side (server) if known.
	DestIP   string `json:"destIP,omitempty"`
	DestPort uint16 `json:"destPort,omitempty"`
	// InfoHash is the 40-char hex infohash if known.
	InfoHash string `json:"infoHash,omitempty"`
	// TorrentName is filled in when the torrent is known locally.
	TorrentName string `json:"torrentName,omitempty"`
	// NodeID / PeerID are hex-encoded DHT node or BitTorrent peer IDs.
	NodeID string `json:"nodeID,omitempty"`
	PeerID string `json:"peerID,omitempty"`
	// Tracker is the tracker URL for tracker events.
	Tracker string `json:"tracker,omitempty"`
	// Bytes is the packet/message size when known.
	Bytes int `json:"bytes,omitempty"`
	// Error, when set, records a failure reason.
	Error string `json:"error,omitempty"`
}
