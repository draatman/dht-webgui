package geoip

import (
	"container/list"
	"net/netip"
	"sync"
)

const (
	defaultCacheCapacity = 100_000
	ipv4PrefixBits       = 24
	ipv6PrefixBits       = 56
)

// cacheKey is a coarse network prefix so that hits from the same /24 or /56
// share a lookup result, which keeps the cache small and highly effective while
// still resolving city-level detail for the vast majority of hosts.
type cacheKey struct {
	addr netip.Addr
	bits uint8
}

func newCacheKey(ip netip.Addr) cacheKey {
	addr := ip.Unmap()
	if addr.Is4() {
		prefix, _ := addr.Prefix(ipv4PrefixBits)

		return cacheKey{addr: prefix.Addr(), bits: ipv4PrefixBits}
	}

	prefix, _ := addr.Prefix(ipv6PrefixBits)

	return cacheKey{addr: prefix.Addr(), bits: ipv6PrefixBits}
}

type cacheEntry struct {
	key   cacheKey
	value Location
}

type locationCache struct {
	mu       sync.Mutex
	capacity int
	order    *list.List
	items    map[cacheKey]*list.Element
	hits     uint64
	misses   uint64
}

func newLocationCache(capacity int) *locationCache {
	if capacity <= 0 {
		capacity = defaultCacheCapacity
	}

	return &locationCache{
		capacity: capacity,
		order:    list.New(),
		items:    make(map[cacheKey]*list.Element, capacity),
	}
}

func (c *locationCache) get(ip netip.Addr) (Location, bool) {
	key := newCacheKey(ip)

	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		c.hits++

		return el.Value.(*cacheEntry).value, true
	}

	c.misses++

	return Location{}, false
}

func (c *locationCache) put(ip netip.Addr, loc Location) {
	key := newCacheKey(ip)

	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		el.Value.(*cacheEntry).value = loc
		c.order.MoveToFront(el)

		return
	}

	el := c.order.PushFront(&cacheEntry{key: key, value: loc})
	c.items[key] = el

	if c.order.Len() > c.capacity {
		last := c.order.Back()
		if last != nil {
			c.order.Remove(last)
			delete(c.items, last.Value.(*cacheEntry).key)
		}
	}
}

func (c *locationCache) stats() (size int, hits, misses uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.order.Len(), c.hits, c.misses
}

func (c *locationCache) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.order.Init()
	c.items = make(map[cacheKey]*list.Element, c.capacity)
}
