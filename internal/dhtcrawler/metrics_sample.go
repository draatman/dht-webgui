package dhtcrawler

import (
	"context"
	"time"
)

// sampleMetrics periodically feeds routing-table and hash-space sizes to the
// live event bus so the UI can display "proof of crawl" metrics.
func (c *crawler) sampleMetrics(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.publishMetrics()
		}
	}
}

func (c *crawler) publishMetrics() {
	if c.events == nil {
		return
	}

	nodes := len(c.kTable.GetClosestNodes(c.soughtNodeID.Get()))
	hashes := c.kTable.SampleHashesAndNodes().TotalHashes

	c.events.NoteKTable(nodes, hashes)
}
