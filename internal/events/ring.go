package events

import (
	"sync"
	"time"
)

// ring is a fixed-capacity, thread-safe circular buffer of items.
type ring[T any] struct {
	mu    sync.RWMutex
	items []T
	head  int // index of the next write
	size  int // number of valid items
}

func newRing[T any](capacity int) *ring[T] {
	if capacity <= 0 {
		capacity = 1
	}

	return &ring[T]{items: make([]T, capacity)}
}

func (r *ring[T]) push(item T) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[r.head] = item
	r.head = (r.head + 1) % len(r.items)

	if r.size < len(r.items) {
		r.size++
	}
}

// snapshot returns up to limit items, newest first. When limit <= 0 all items
// are returned (newest first).
func (r *ring[T]) snapshot(limit int) []T {
	r.mu.RLock()
	defer r.mu.RUnlock()

	count := r.size
	if limit > 0 && limit < count {
		count = limit
	}

	out := make([]T, 0, count)

	// Walk backwards from the most recently written item.
	idx := (r.head - 1 + len(r.items)) % len(r.items)

	for i := 0; i < count; i++ {
		out = append(out, r.items[idx])
		idx = (idx - 1 + len(r.items)) % len(r.items)
	}

	return out
}

func (r *ring[T]) pageBefore(limit int, start bool, match, cursor func(T) bool) ([]T, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]T, 0)
	idx := (r.head - 1 + len(r.items)) % len(r.items)
	for i := 0; i < r.size; i++ {
		if !start {
			if cursor(r.items[idx]) {
				start = true
			}
		} else if match(r.items[idx]) {
			out = append(out, r.items[idx])
			if limit > 0 && len(out) >= limit {
				break
			}
		}
		idx = (idx - 1 + len(r.items)) % len(r.items)
	}
	return out, start
}

// windowSince returns items with a timestamp >= cutoff, newest first. The
// timestampFn extracts a unix-millisecond time from an item.
func (r *ring[T]) windowSince(cutoffMs int64, timestampFn func(T) int64, limit int) []T {
	r.mu.RLock()
	defer r.mu.RUnlock()

	count := r.size
	if limit > 0 && limit < count {
		count = limit
	}
	out := make([]T, 0, count)
	idx := (r.head - 1 + len(r.items)) % len(r.items)
	for i := 0; i < r.size; i++ {
		item := r.items[idx]
		if timestampFn(item) >= cutoffMs {
			out = append(out, item)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
		idx = (idx - 1 + len(r.items)) % len(r.items)
	}
	return out
}

func (r *ring[T]) len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.size
}

func unixMilli(t time.Time) int64 {
	return t.UnixMilli()
}
