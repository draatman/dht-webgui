package events

import "time"

// Stats returns the current crawl metrics snapshot.
func (b *bus) Stats() CrawlMetrics {
	now := time.Now()

	b.pktMu.Lock()
	pps := ratePerSecond(b.pktBuckets, now, 5)
	ipm := ratePerMinute(b.hashBuckets, now, 5)
	metaOK := ratePerMinute(b.metaOKBucket, now, 5)
	okTotal, errTotal := sumBuckets(b.metaOKBucket, b.metaErrBucket, now, 5*60)
	b.pktMu.Unlock()

	b.infohashMu.Lock()
	totalInfohashes := b.infohashSeen.Count()
	b.infohashMu.Unlock()

	ratio := 0.0
	if okTotal+errTotal > 0 {
		ratio = float64(okTotal) / float64(okTotal+errTotal)
	}

	return CrawlMetrics{
		RoutingTableSize:          int(b.kNodes.Load()),
		KnownHashes:               int(b.kHashes.Load()),
		PacketsPerSecond:          pps,
		InfohashesPerMinute:       ipm,
		MetadataFetchPerMinute:    metaOK,
		MetadataFetchSuccessRatio: ratio,
		TotalConnections:          b.totalConnections.Load(),
		TotalInfohashes:           totalInfohashes,
		TotalMetadataFetches:      b.totalMetadataOK.Load(),
		TrackerPeers:              b.trackerPeers.Load(),
		TrackedIPs:                b.stats.size(),
		UptimeSeconds:             int64(now.Sub(b.startedAt).Seconds()),
	}
}

func (b *bus) bumpBucket(buckets map[int64]uint64, delta uint64) {
	sec := time.Now().Unix()

	b.pktMu.Lock()
	buckets[sec] += delta
	b.pktMu.Unlock()
}

func ratePerSecond(buckets map[int64]uint64, now time.Time, windowSec int64) float64 {
	start := now.Unix() - windowSec

	var total uint64

	for sec, v := range buckets {
		if sec >= start {
			total += v
		}
	}

	if windowSec <= 0 {
		return 0
	}

	return float64(total) / float64(windowSec)
}

func ratePerMinute(buckets map[int64]uint64, now time.Time, windowMin int64) float64 {
	windowSec := windowMin * 60
	start := now.Unix() - windowSec

	var total uint64

	for sec, v := range buckets {
		if sec >= start {
			total += v
		}
	}

	if windowSec <= 0 {
		return 0
	}

	return float64(total) * 60.0 / float64(windowSec)
}

func sumBuckets(a, b map[int64]uint64, now time.Time, windowSec int64) (uint64, uint64) {
	start := now.Unix() - windowSec

	var sumA, sumB uint64

	for sec, v := range a {
		if sec >= start {
			sumA += v
		}
	}

	for sec, v := range b {
		if sec >= start {
			sumB += v
		}
	}

	return sumA, sumB
}

// sweep periodically trims rate buckets, the IP store and torrent refs.
func (b *bus) sweep() {
	ticker := time.NewTicker(statsSweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-b.sweepStop:
			return
		case <-ticker.C:
			now := time.Now()
			cutoff := now.Unix() - int64(statsRetention/time.Second)

			b.pktMu.Lock()
			pruneBuckets(b.pktBuckets, cutoff)
			pruneBuckets(b.hashBuckets, cutoff)
			pruneBuckets(b.metaOKBucket, cutoff)
			pruneBuckets(b.metaErrBucket, cutoff)
			b.pktMu.Unlock()

			b.stats.sweep(now.UnixMilli())

			b.compressTorrents()
		}
	}
}

func pruneBuckets(buckets map[int64]uint64, cutoffSec int64) {
	for sec := range buckets {
		if sec < cutoffSec {
			delete(buckets, sec)
		}
	}
}

// compressTorrents caps the torrent-ref cache at a sane size.
func (b *bus) compressTorrents() {
	const maxTorrentRefs = 50_000

	b.torrentMu.Lock()
	defer b.torrentMu.Unlock()

	if len(b.torrents) <= maxTorrentRefs {
		return
	}

	over := len(b.torrents) - maxTorrentRefs
	for k := range b.torrents {
		if over <= 0 {
			break
		}

		delete(b.torrents, k)

		over--
	}
}

// Stop halts the background sweep. It is safe to call multiple times; the first
// call closes the stop channel and subsequent calls are no-ops.
func (b *bus) Stop() {
	b.sweepOnce.Do(func() {
		close(b.sweepStop)
	})
}
