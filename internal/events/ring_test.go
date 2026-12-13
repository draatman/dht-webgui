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
