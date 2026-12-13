package events

import (
	"sort"
	"sync"
	"time"
)

// ipStatsStore keeps bounded per-IP hit statistics with 1m/1h/24h windows.
type ipStatsStore struct {
	mu      sync.RWMutex
	entries map[string]*ipStatsEntry
	max     int
}

type ipStatHit struct {
	ts int64
}

type ipStatsEntry struct {
	ip           string
	hits         uint64
	firstSeen    int64
	lastSeen     int64
	events       map[string]uint64
	ports        map[uint16]uint64
	infohashes   []string
	ihSet        map[string]struct{}
	nodeIDs      []string
	peerIDs      []string
	reverseDNS   string
	lastEvent    string
	lastSource   string
	lastProtocol string
	lastPort     uint16
	lastDest     string
	// ring of hit timestamps for rolling windows (last 24h)
	timestamps []int64
}

func newIPStatsStore() *ipStatsStore {
	return &ipStatsStore{
		entries: make(map[string]*ipStatsEntry),
		max:     100_000,
	}
}

func (s *ipStatsStore) record(c Connection) {
	now := time.Now().UnixMilli()

	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.entries[c.IP]
	if !ok {
		if len(s.entries) >= s.max {
			// At capacity: evict a stale entry (cheap scan) instead of growing
			// unbounded. Scanning one key is enough under steady churn.
			for k := range s.entries {
				delete(s.entries, k)
				break
			}
		}

		e = &ipStatsEntry{
			ip:         c.IP,
			firstSeen:  now,
			events:     make(map[string]uint64),
			ports:      make(map[uint16]uint64),
			ihSet:      make(map[string]struct{}),
			infohashes: make([]string, 0, maxInfoHashesPerIP),
			timestamps: make([]int64, 0, 64),
		}
		s.entries[c.IP] = e
	}

	e.hits++
	e.lastSeen = now
	e.lastEvent = c.Event
	e.lastSource = c.Source
	e.lastProtocol = c.Protocol
	e.lastPort = c.Port
	e.lastDest = destString(c)

	if c.Event != "" {
		e.events[c.Event]++
	}

	if c.Port != 0 {
		e.ports[c.Port]++
	}

	if c.InfoHash != "" {
		if _, seen := e.ihSet[c.InfoHash]; !seen {
			e.ihSet[c.InfoHash] = struct{}{}
			e.infohashes = append(e.infohashes, c.InfoHash)

			if len(e.infohashes) > maxInfoHashesPerIP {
				drop := e.infohashes[0]
				e.infohashes = e.infohashes[1:]
				delete(e.ihSet, drop)
			}
		}
	}

	if c.NodeID != "" {
		e.nodeIDs = appendBounded(e.nodeIDs, c.NodeID, maxIDsPerIP)
	}

	if c.PeerID != "" {
		e.peerIDs = appendBounded(e.peerIDs, c.PeerID, maxIDsPerIP)
	}

	e.timestamps = append(e.timestamps, now)

	s.trim(e, now)
}

func destString(c Connection) string {
	if c.DestIP == "" && c.DestPort == 0 {
		return ""
	}

	host := c.DestIP
	if host == "" {
		host = "*"
	}

	return host + ":" + itoa(uint(c.DestPort))
}

func (s *ipStatsStore) trim(e *ipStatsEntry, now int64) {
	cutoff := now - int64(statsRetention/time.Millisecond)

	// timestamps are appended in order, so trim from the front.
	idx := 0
	for idx < len(e.timestamps) && e.timestamps[idx] < cutoff {
		idx++
	}

	if idx > 0 {
		e.timestamps = append(e.timestamps[:0], e.timestamps[idx:]...)
	}
}

func (s *ipStatsStore) setReverseDNS(ip, ptr string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if e, ok := s.entries[ip]; ok {
		e.reverseDNS = ptr
	}
}

func (s *ipStatsStore) snapshot(ip string) (IPStats, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, ok := s.entries[ip]
	if !ok {
		return IPStats{}, false
	}

	now := time.Now().UnixMilli()

	return e.toStats(now), true
}

func (e *ipStatsEntry) toStats(now int64) IPStats {
	st := IPStats{
		IP:           e.ip,
		Hits:         e.hits,
		FirstSeen:    e.firstSeen,
		LastSeen:     e.lastSeen,
		Events:       make(map[string]uint64, len(e.events)),
		Ports:        make(map[uint16]uint64, len(e.ports)),
		InfoHashes:   append([]string{}, e.infohashes...),
		NodeIDs:      append([]string{}, e.nodeIDs...),
		PeerIDs:      append([]string{}, e.peerIDs...),
		ReverseDNS:   e.reverseDNS,
		LastEvent:    e.lastEvent,
		LastSource:   e.lastSource,
		LastProtocol: e.lastProtocol,
		LastPort:     e.lastPort,
		LastDest:     e.lastDest,
	}

	for k, v := range e.events {
		st.Events[k] = v
	}

	for k, v := range e.ports {
		st.Ports[k] = v
	}

	oneMin := now - 60_000
	oneHour := now - 3_600_000
	twentyFour := now - 86_400_000

	for _, ts := range e.timestamps {
		if ts >= oneMin {
			st.Hits1m++
		}

		if ts >= oneHour {
			st.Hits1h++
		}

		if ts >= twentyFour {
			st.Hits24h++
		}
	}

	return st
}

func (s *ipStatsStore) top(limit int) []IPStats {
	if limit <= 0 {
		limit = 20
	}

	s.mu.RLock()
	entries := make([]*ipStatsEntry, 0, len(s.entries))

	for _, e := range s.entries {
		entries = append(entries, e)
	}
	s.mu.RUnlock()

	now := time.Now().UnixMilli()

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].hits > entries[j].hits
	})

	if len(entries) > limit {
		entries = entries[:limit]
	}

	out := make([]IPStats, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.toStats(now))
	}

	return out
}

func (s *ipStatsStore) size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.entries)
}

func (s *ipStatsStore) sweep(now int64) {
	cutoff := now - int64(statsRetention/time.Millisecond)

	s.mu.Lock()
	defer s.mu.Unlock()

	for ip, e := range s.entries {
		if e.lastSeen < cutoff {
			delete(s.entries, ip)
		}
	}
}

func appendBounded(list []string, value string, max int) []string {
	// De-dupe the most recent few entries to avoid noise.
	for _, v := range list {
		if v == value {
			return list
		}
	}

	list = append(list, value)
	if len(list) > max {
		list = list[1:]
	}

	return list
}
