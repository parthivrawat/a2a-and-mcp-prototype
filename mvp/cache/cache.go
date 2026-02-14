package cache

import "time"

// Metrics holds cache hit/miss counters.
type Metrics struct {
	Hits   uint64
	Misses uint64
}

// HitRatio returns hits / (hits + misses), or 0 if none.
func (m *Metrics) HitRatio() float64 {
	total := m.Hits + m.Misses
	if total == 0 {
		return 0
	}
	return float64(m.Hits) / float64(total)
}

// Cache is the interface for key-value cache with TTL and optional size limit.
type Cache interface {
	// Get returns the value for key and true if found and not expired; false on miss.
	Get(key string) (value string, ok bool)
	// Set stores value for key with the given TTL. May evict if at capacity.
	Set(key, value string, ttl time.Duration)
	// Delete removes the key.
	Delete(key string)
	// Size returns the current number of entries.
	Size() int
	// Clear removes all entries and resets metrics.
	Clear()
	// Metrics returns a copy of hit/miss metrics.
	Metrics() Metrics
}
