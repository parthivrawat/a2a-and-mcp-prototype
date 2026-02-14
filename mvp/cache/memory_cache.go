package cache

import (
	"sync"
	"time"
)

type entry struct {
	value   string
	expires int64
}

// MemoryCache is an in-memory cache with TTL and max size (LRU-style eviction when full).
type MemoryCache struct {
	mu       sync.RWMutex
	data     map[string]entry
	maxSize  int
	hits     uint64
	misses   uint64
	keys     []string
	keyIndex map[string]int
}

// NewMemoryCache creates a cache with the given max entries (0 = unbounded).
func NewMemoryCache(maxSize int) *MemoryCache {
	return &MemoryCache{
		data:     make(map[string]entry),
		maxSize:  maxSize,
		keys:     make([]string, 0, maxSize),
		keyIndex: make(map[string]int),
	}
}

// Get returns the value if present and not expired; records hit or miss.
func (c *MemoryCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.data[key]
	if !ok {
		c.misses++
		return "", false
	}
	if time.Now().UnixNano() >= e.expires {
		delete(c.data, key)
		if i, has := c.keyIndex[key]; has {
			c.removeKeyAt(i)
		}
		c.misses++
		return "", false
	}
	c.hits++
	c.moveToFront(key)
	return e.value, true
}

// Set stores the value with TTL. Evicts oldest if at max size.
func (c *MemoryCache) Set(key, value string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	expires := time.Now().Add(ttl).UnixNano()
	if c.maxSize > 0 && len(c.data) >= c.maxSize {
		if _, exists := c.data[key]; !exists {
			// evict oldest (first in keys: least recently used / first inserted)
			if len(c.keys) > 0 {
				oldest := c.keys[0]
				delete(c.data, oldest)
				c.removeKeyAt(0)
			}
		}
	}
	c.data[key] = entry{value: value, expires: expires}
	c.ensureKey(key)
}

// Delete removes the key.
func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
	if i, has := c.keyIndex[key]; has {
		c.removeKeyAt(i)
		delete(c.keyIndex, key)
	}
}

// Size returns the current number of entries.
func (c *MemoryCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// Clear removes all entries and resets metrics.
func (c *MemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]entry)
	c.keys = c.keys[:0]
	for k := range c.keyIndex {
		delete(c.keyIndex, k)
	}
	c.hits = 0
	c.misses = 0
}

// Metrics returns a copy of hit/miss counts.
func (c *MemoryCache) Metrics() Metrics {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Metrics{Hits: c.hits, Misses: c.misses}
}

func (c *MemoryCache) ensureKey(key string) {
	if _, has := c.keyIndex[key]; has {
		c.moveToFront(key)
		return
	}
	c.keyIndex[key] = len(c.keys)
	c.keys = append(c.keys, key)
}

func (c *MemoryCache) moveToFront(key string) {
	i, ok := c.keyIndex[key]
	if !ok || i == 0 {
		return
	}
	// move key from i to 0, shift others
	copy(c.keys[1:i+1], c.keys[0:i])
	c.keys[0] = key
	for j := 0; j <= i; j++ {
		c.keyIndex[c.keys[j]] = j
	}
}

func (c *MemoryCache) removeKeyAt(i int) {
	k := c.keys[i]
	c.keys = append(c.keys[:i], c.keys[i+1:]...)
	delete(c.keyIndex, k)
	for j := i; j < len(c.keys); j++ {
		c.keyIndex[c.keys[j]] = j
	}
}
