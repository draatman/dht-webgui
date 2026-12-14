package events

import (
	"reflect"
	"testing"
)

func TestWindowSinceUnorderedTimestampsAndWraparound(t *testing.T) {
	r := newRing[int64](4)
	for _, timestamp := range []int64{999, 110, 50, 100, 120} {
		r.push(timestamp)
	}

	timestamp := func(v int64) int64 { return v }

	for _, tt := range []struct {
		name  string
		limit int
		want  []int64
	}{
		{"unlimited", 0, []int64{120, 100, 110}},
		{"limited", 2, []int64{120, 100}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.windowSince(100, timestamp, tt.limit); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConnectionsForIPFiltersBeforeLimit(t *testing.T) {
	b := NewBus()
	defer b.Stop()
	for _, conn := range []Connection{
		{IP: "192.0.2.1", Event: "older"},
		{IP: "192.0.2.1", Event: "newer"},
		{IP: "192.0.2.2", Event: "other"},
	} {
		b.PublishConnection(conn)
	}
	got, found := b.ConnectionsForIP("192.0.2.1", 0, 1)
	if !found || len(got) != 1 || got[0].Event != "newer" {
		t.Fatalf("unexpected filtered history: %+v", got)
	}
	next, found := b.ConnectionsForIP("192.0.2.1", got[0].ID, 1)
	if !found || len(next) != 1 || next[0].Event != "older" {
		t.Fatalf("unexpected next page: %+v", next)
	}
	if _, found = b.ConnectionsForIP("192.0.2.1", 999999, 1); found {
		t.Fatal("missing cursor was accepted")
	}
}
