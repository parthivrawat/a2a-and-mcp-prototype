package cache

import "time"

// ContextCacheAdapter adapts Cache to the vector package's ContextCache interface (TTL in seconds).
// Use when passing a MemoryCache to vector.ContextManagerConfig.Cache.
type ContextCacheAdapter struct {
	Cache Cache
}

// Get returns the value for key.
func (a *ContextCacheAdapter) Get(key string) (string, bool) {
	if a == nil || a.Cache == nil {
		return "", false
	}
	return a.Cache.Get(key)
}

// SetWithTTL stores the value with TTL in seconds.
func (a *ContextCacheAdapter) SetWithTTL(key, value string, ttlSeconds int) {
	if a == nil || a.Cache == nil {
		return
	}
	a.Cache.Set(key, value, time.Duration(ttlSeconds)*time.Second)
}
