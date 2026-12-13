package dht

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/draatman/bitmagnet-extended/internal/database"
)

type statsCounters struct {
	incomingQueries  atomic.Int64
	infoHashes       atomic.Int64
	metadataAttempts atomic.Int64
	metadataFetches  atomic.Int64
	metadataFailures atomic.Int64
	mu               sync.RWMutex
	snapshot         database.Stats
	lastTotalQueries int64
	lastInfoHashes   int64
	lastSample       time.Time
}

func (c *Crawler) runStats(ctx context.Context) {
	defer c.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	c.updateStats()
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-ticker.C:
			c.updateStats()
		}
	}
}

func (c *Crawler) updateStats() {
	now := time.Now()
	var outbound int64
	routing := 0
	for _, server := range c.servers {
		s := server.Stats()
		outbound += s.OutboundQueriesAttempted
		routing += s.Nodes
	}
	total := outbound + c.stats.incomingQueries.Load()
	hashes := c.stats.infoHashes.Load()
	c.stats.mu.Lock()
	elapsed := now.Sub(c.stats.lastSample).Seconds()
	if c.stats.lastSample.IsZero() || elapsed < 1 {
		elapsed = 5
	}
	qps := float64(total-c.stats.lastTotalQueries) / elapsed
	ihpm := float64(hashes-c.stats.lastInfoHashes) * 60 / elapsed
	if qps < 0 {
		qps = 0
	}
	if ihpm < 0 {
		ihpm = 0
	}
	c.stats.lastTotalQueries = total
	c.stats.lastInfoHashes = hashes
	c.stats.lastSample = now
	c.stats.snapshot = database.Stats{RoutingNodes: routing, QueriesPerSec: qps, InfoHashesPerMin: ihpm,
		MetadataFetches: c.stats.metadataFetches.Load(), MetadataAttempts: c.stats.metadataAttempts.Load(),
		MetadataFailures: c.stats.metadataFailures.Load(), TotalInfoHashes: hashes,
		UptimeSeconds: int64(now.Sub(c.startTime).Seconds()), UpdatedAt: now.UTC().Format(time.RFC3339)}
	snapshot := c.stats.snapshot
	c.stats.mu.Unlock()
	if err := c.cfg.DB.RecordStats(routing, qps, ihpm, snapshot.MetadataFetches); err != nil {
		c.cfg.Logger.Errorf("record stats: %v", err)
	}
	message := fmt.Sprintf("DHT live: nodes=%d qps=%.2f infohashes/min=%.2f metadata=%d attempts=%d failures=%d",
		routing, qps, ihpm, snapshot.MetadataFetches, snapshot.MetadataAttempts, snapshot.MetadataFailures)
	c.cfg.Logger.Info(message)
	if c.cfg.Events != nil {
		c.cfg.Events.Publish("stats", message, snapshot)
	}
}

func (c *Crawler) StatsSnapshot() database.Stats {
	stats, _ := c.cfg.DB.GetStats()
	if stats == nil {
		stats = &database.Stats{}
	}
	c.stats.mu.RLock()
	live := c.stats.snapshot
	c.stats.mu.RUnlock()
	if live.UpdatedAt != "" {
		stats.RoutingNodes = live.RoutingNodes
		stats.QueriesPerSec = live.QueriesPerSec
		stats.InfoHashesPerMin = live.InfoHashesPerMin
		stats.UpdatedAt = live.UpdatedAt
	}
	stats.MetadataFetches = c.stats.metadataFetches.Load()
	stats.MetadataAttempts = c.stats.metadataAttempts.Load()
	stats.MetadataFailures = c.stats.metadataFailures.Load()
	stats.TotalInfoHashes = c.stats.infoHashes.Load()
	stats.UptimeSeconds = live.UptimeSeconds
	return *stats
}
