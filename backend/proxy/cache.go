package proxy

import (
	"sync"
	"sync/atomic"
	"time"
)

type cacheEntry struct {
	value     any
	expiresAt time.Time
}

// TTLCache is a thread-safe in-memory response cache with injectable clock and hit/miss tracking.
type TTLCache struct {
	mu      sync.RWMutex
	ttl     time.Duration
	nowFn   func() time.Time
	entries map[string]cacheEntry
	hits    atomic.Int64
	misses  atomic.Int64
}

// NewTTLCache constructs a TTLCache with the given TTL and optional clock (defaults to time.Now).
func NewTTLCache(ttl time.Duration, nowFn func() time.Time) *TTLCache {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &TTLCache{
		ttl:     ttl,
		nowFn:   nowFn,
		entries: make(map[string]cacheEntry),
	}
}

// Get retrieves a non-expired entry from the cache and records a hit or miss.
func (c *TTLCache) Get(key string) (any, bool) {
	if c == nil || c.ttl <= 0 {
		if c != nil {
			c.misses.Add(1)
		}
		return nil, false
	}

	now := c.nowFn()
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()

	if !ok {
		c.misses.Add(1)
		return nil, false
	}
	if !now.Before(entry.expiresAt) {
		c.mu.Lock()
		// Re-check under write lock in case another goroutine refreshed the entry.
		if cur, exists := c.entries[key]; exists && !c.nowFn().Before(cur.expiresAt) {
			delete(c.entries, key)
		}
		c.mu.Unlock()
		c.misses.Add(1)
		return nil, false
	}

	c.hits.Add(1)
	return entry.value, true
}

// Set stores a value under key for the configured TTL.
func (c *TTLCache) Set(key string, value any) {
	if c == nil || c.ttl <= 0 {
		return
	}
	now := c.nowFn()
	c.mu.Lock()
	c.entries[key] = cacheEntry{
		value:     value,
		expiresAt: now.Add(c.ttl),
	}
	c.mu.Unlock()
}

// Hits returns the total number of cache hits.
func (c *TTLCache) Hits() int64 {
	if c == nil {
		return 0
	}
	return c.hits.Load()
}

// Misses returns the total number of cache misses.
func (c *TTLCache) Misses() int64 {
	if c == nil {
		return 0
	}
	return c.misses.Load()
}
