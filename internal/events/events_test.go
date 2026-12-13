package events

import (
	"testing"
	"time"
)

func TestPublishSubscribeAndCancel(t *testing.T) {
	b := NewBroker(2)
	defer b.Close()
	ch, cancel := b.Subscribe()
	b.Publish("stats", "one", nil)
	select {
	case e := <-ch:
		if e.Message != "one" || e.Timestamp.IsZero() {
			t.Fatalf("event=%+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("event not delivered")
	}
	cancel()
	cancel()
	if _, ok := <-ch; ok {
		t.Fatal("channel remained open")
	}
}
