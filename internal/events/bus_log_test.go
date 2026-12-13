package events

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestConnectionsProduceLiveLogs(t *testing.T) {
	b := NewBus()
	defer b.Stop()
	ch, unsubscribe := b.SubscribeLogs("test")
	defer unsubscribe()

	b.PublishConnection(Connection{
		Time: 123, Source: SourceDHT, Event: EventDHTGetPeers,
		IP: "192.0.2.1", InfoHash: "abc", Protocol: "udp",
	})
	entry := <-ch
	if entry.ID == 0 || entry.Time != 123 || entry.Level != "info" ||
		entry.Event != EventDHTGetPeers || entry.IP != "192.0.2.1" ||
		entry.InfoHash != "abc" || entry.Protocol != "udp" {
		t.Fatalf("unexpected live log: %+v", entry)
	}

	logs := b.Logs(10)
	if len(logs) != 1 || logs[0].ID != entry.ID {
		t.Fatalf("missing log history: %+v", logs)
	}

	b.PublishConnection(Connection{Event: EventMetadataFailure, Error: "timeout"})
	entry = <-ch
	if entry.Level != "error" || !strings.Contains(entry.Message, "timeout") {
		t.Fatalf("unexpected error log: %+v", entry)
	}
}

func TestPublishWhileUnsubscribing(t *testing.T) {
	b := NewBus()
	defer b.Stop()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			b.PublishConnection(Connection{Event: EventDHTGetPeers})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			id := fmt.Sprint(i)
			_, unsubConnections := b.SubscribeConnections(id)
			_, unsubLogs := b.SubscribeLogs(id)
			unsubConnections()
			unsubLogs()
		}
	}()
	wg.Wait()
}

func TestStatsCountDistinctInfohashesConcurrently(t *testing.T) {
	b := NewBus()
	defer b.Stop()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				b.PublishConnection(Connection{InfoHash: fmt.Sprintf("hash-%d", j)})
			}

		}()
	}
	wg.Wait()
	if got := b.Stats().TotalInfohashes; got != 20 {
		t.Fatalf("distinct hashes = %d, want 20", got)
	}
}

func TestDistinctInfohashEstimate(t *testing.T) {
	b := NewBus()
	defer b.Stop()
	const count = 50000
	for i := 0; i < count; i++ {
		b.PublishConnection(Connection{InfoHash: fmt.Sprintf("hash-%d", i)})
	}
	got := b.Stats().TotalInfohashes
	if got < count*95/100 || got > count*105/100 {
		t.Fatalf("distinct hash estimate = %d, want within 5%% of %d", got, count)
	}
}
