package events

import (
	"crypto/sha256"
	"strconv"
	"sync"
	"time"
)

func itoa(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}

// PublishConnection records a connection event and fans it out.
func (b *bus) PublishConnection(c Connection) {
	if c.Time == 0 {
		c.Time = time.Now().UnixMilli()
	}

	c.ID = b.connSeq.Add(1)

	b.connRing.push(c)
	b.stats.record(c)
	b.totalConnections.Add(1)

	level := "info"
	message := c.Event
	if c.Error != "" {
		level = "error"
		message += ": " + c.Error
	}
	b.PublishLog(LogEntry{
		Time: c.Time, Level: level, Logger: c.Source, Message: message,
		Event: c.Event, IP: c.IP, InfoHash: c.InfoHash, Protocol: c.Protocol,
	})

	if c.InfoHash != "" {
		hash := sha256.Sum256([]byte(c.InfoHash))
		b.infohashMu.Lock()
		b.infohashSeen.Add(hash[:])
		seenRecently := b.recentHashes.TestAndAdd([]byte(c.InfoHash))
		b.infohashMu.Unlock()
		if !seenRecently {
			b.bumpBucket(b.hashBuckets, 1)
		}
	}

	if c.Event == EventMetadataSuccess {
		b.totalMetadataOK.Add(1)
		b.bumpBucket(b.metaOKBucket, 1)
	} else if c.Event == EventMetadataFailure {
		b.bumpBucket(b.metaErrBucket, 1)
	}

	if c.Source == SourceTracker && c.Event == EventTrackerPeer {
		b.trackerPeers.Add(1)
	}

	if c.Source == SourceDHT || c.Protocol == "udp" {
		b.bumpBucket(b.pktBuckets, 1)
	}

	b.connMu.RLock()
	for _, s := range b.connSubs {
		select {
		case s.ch <- c:
		default:
			// Slow consumer: drop rather than block the crawler.
		}
	}
	b.connMu.RUnlock()
}

// PublishLog records a log entry and fans it out.
func (b *bus) PublishLog(e LogEntry) {
	if e.Time == 0 {
		e.Time = time.Now().UnixMilli()
	}

	e.ID = b.logSeq.Add(1)

	b.logRing.push(e)

	b.logMu.RLock()
	for _, s := range b.logSubs {
		select {
		case s.ch <- e:
		default:
		}
	}
	b.logMu.RUnlock()
}

// SubscribeConnections registers a live connection subscriber.
func (b *bus) SubscribeConnections(id string) (<-chan Connection, func()) {
	sub := &subscriber[Connection]{id: id, ch: make(chan Connection, defaultSubscriberBuffer)}

	b.connMu.Lock()
	b.connSubs[id] = sub
	b.connMu.Unlock()

	return sub.ch, func() {
		b.connMu.Lock()
		if cur, ok := b.connSubs[id]; ok && cur == sub {
			delete(b.connSubs, id)
			close(sub.ch)
		}
		b.connMu.Unlock()
	}
}

// SubscribeLogs registers a live log subscriber.
func (b *bus) SubscribeLogs(id string) (<-chan LogEntry, func()) {
	sub := &subscriber[LogEntry]{id: id, ch: make(chan LogEntry, defaultSubscriberBuffer)}

	b.logMu.Lock()
	b.logSubs[id] = sub
	b.logMu.Unlock()

	return sub.ch, func() {
		b.logMu.Lock()
		if cur, ok := b.logSubs[id]; ok && cur == sub {
			delete(b.logSubs, id)
			close(sub.ch)
		}
		b.logMu.Unlock()
	}
}

// Connections returns up to limit recent connections, newest first.
func (b *bus) Connections(limit int) []Connection {
	return b.connRing.snapshot(limit)
}

// ConnectionsSince returns connections newer than cutoffMs, newest first.
func (b *bus) ConnectionsSince(cutoffMs int64, limit int) []Connection {
	return b.connRing.windowSince(cutoffMs, func(c Connection) int64 { return c.Time }, limit)
}

func (b *bus) ConnectionsForIP(ip string, before uint64, limit int) ([]Connection, bool) {
	return b.connRing.pageBefore(limit, before == 0,
		func(c Connection) bool { return c.IP == ip },
		func(c Connection) bool { return c.IP == ip && c.ID == before })
}

// Logs returns up to limit recent log entries, newest first.
func (b *bus) Logs(limit int) []LogEntry {
	return b.logRing.snapshot(limit)
}

// IPStats returns the aggregated stats for an IP.
func (b *bus) IPStats(ip string) (IPStats, bool) {
	return b.stats.snapshot(ip)
}

// SetReverseDNS lets the DNS resolver attach a PTR result.
func (b *bus) SetReverseDNS(ip, ptr string) {
	b.stats.setReverseDNS(ip, ptr)
}

// TopIPs returns the top IPs ordered by hits.
func (b *bus) TopIPs(limit int) []IPStats {
	return b.stats.top(limit)
}

// NoteKTable reports routing table size and known hash count.
func (b *bus) NoteKTable(nodes, hashes int) {
	b.kNodes.Store(int64(nodes))
	b.kHashes.Store(int64(hashes))
}

// NoteTorrent associates an infohash with a display name for the inspector.
func (b *bus) NoteTorrent(infoHash, name string, size uint64, files int) {
	if infoHash == "" {
		return
	}

	b.torrentMu.Lock()
	b.torrents[infoHash] = TorrentRef{InfoHash: infoHash, Name: name, Size: size, Files: files}
	b.torrentMu.Unlock()
}

// TorrentRef returns the display name for an infohash if known.
func (b *bus) TorrentRef(infoHash string) (TorrentRef, bool) {
	b.torrentMu.RLock()
	defer b.torrentMu.RUnlock()

	ref, ok := b.torrents[infoHash]

	return ref, ok
}

var _ = sync.Map{}
