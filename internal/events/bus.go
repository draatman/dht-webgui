package events

import (
	"sync"
	"sync/atomic"
	"time"

	boom "github.com/tylertreat/BoomFilters"
)

// Bus is the interface consumed by producers (crawler, tracker, logging) and
// consumers (HTTP SSE handlers).
type Bus interface {
	// PublishConnection records a connection event and fans it out to
	// subscribers.
	PublishConnection(c Connection)
	// PublishLog records a log entry and fans it out to subscribers.
	PublishLog(e LogEntry)
	// SubscribeConnections returns a channel of live connections plus an
	// unsubscribe function.
	SubscribeConnections(id string) (<-chan Connection, func())
	// SubscribeLogs returns a channel of live log entries plus an unsubscribe
	// function.
	SubscribeLogs(id string) (<-chan LogEntry, func())
	// Connections returns up to limit recent connections, newest first.
	Connections(limit int) []Connection
	// ConnectionsSince returns connections at or after cutoffMs, newest first.
	ConnectionsSince(cutoffMs int64, limit int) []Connection
	// ConnectionsForIP returns matching events before a retained cursor, newest first.
	ConnectionsForIP(ip string, before uint64, limit int) ([]Connection, bool)
	// Logs returns up to limit recent log entries, newest first.
	Logs(limit int) []LogEntry
	// IPStats returns the aggregated stats for an IP.
	IPStats(ip string) (IPStats, bool)
	// TopIPs returns the IPs with the most hits, ordered by hits descending.
	TopIPs(limit int) []IPStats
	// Stats returns the current crawl metrics snapshot.
	Stats() CrawlMetrics
	// SetReverseDNS attaches a resolved PTR record to an IP.
	SetReverseDNS(ip, ptr string)
	// Stop halts the background sweep.
	Stop()
	// NoteKTable is called periodically by the crawler to report routing table
	// size and known hashes.
	NoteKTable(nodes, hashes int)
	// NoteTorrent associates an infohash with a display name/size for the
	// inspector.
	NoteTorrent(infoHash, name string, size uint64, files int)
	// TorrentRef returns the display name for an infohash if known.
	TorrentRef(infoHash string) (TorrentRef, bool)
}

const (
	defaultConnectionsCapacity = 25_000
	defaultLogsCapacity        = 10_000
	defaultSubscriberBuffer    = 512
	statsRetention             = 24 * time.Hour
	statsSweepInterval         = 5 * time.Minute
	maxInfoHashesPerIP         = 25
	maxIDsPerIP                = 10
)

type subscriber[T any] struct {
	id string
	ch chan T
}

type bus struct {
	connRing *ring[Connection]
	logRing  *ring[LogEntry]

	connMu   sync.RWMutex
	connSubs map[string]*subscriber[Connection]
	logMu    sync.RWMutex
	logSubs  map[string]*subscriber[LogEntry]

	stats *ipStatsStore

	connSeq atomic.Uint64
	logSeq  atomic.Int64

	// cumulative counters
	totalConnections atomic.Uint64
	totalMetadataOK  atomic.Uint64
	trackerPeers     atomic.Uint64

	// recent activity buckets (second-resolution) for rate calculations
	pktMu         sync.Mutex
	pktBuckets    map[int64]uint64
	hashBuckets   map[int64]uint64
	metaOKBucket  map[int64]uint64
	metaErrBucket map[int64]uint64

	infohashMu   sync.Mutex
	infohashSeen *boom.HyperLogLog
	recentHashes *boom.StableBloomFilter

	kNodes  atomic.Int64
	kHashes atomic.Int64

	torrentMu sync.RWMutex
	torrents  map[string]TorrentRef

	startedAt time.Time
	sweepStop chan struct{}
	sweepOnce sync.Once
}

// NewBus creates a new event bus and starts its background sweep.
func NewBus() Bus {
	infohashSeen, err := boom.NewHyperLogLog(16_384)
	if err != nil {
		panic(err)
	}
	b := &bus{
		connRing:      newRing[Connection](defaultConnectionsCapacity),
		logRing:       newRing[LogEntry](defaultLogsCapacity),
		connSubs:      make(map[string]*subscriber[Connection]),
		logSubs:       make(map[string]*subscriber[LogEntry]),
		stats:         newIPStatsStore(),
		pktBuckets:    make(map[int64]uint64),
		hashBuckets:   make(map[int64]uint64),
		metaOKBucket:  make(map[int64]uint64),
		metaErrBucket: make(map[int64]uint64),
		infohashSeen:  infohashSeen,
		recentHashes:  boom.NewDefaultStableBloomFilter(1_000_000, 0.001),
		torrents:      make(map[string]TorrentRef),
		startedAt:     time.Now(),
		sweepStop:     make(chan struct{}),
	}

	go b.sweep()

	return b
}
