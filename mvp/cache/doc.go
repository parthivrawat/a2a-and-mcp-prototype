// Package cache implements in-memory caching with TTL (time-to-live) and LRU (least recently used)
// eviction for performance optimization in the A2A + MCP system.
//
// # Overview
//
// This package provides a simple, thread-safe in-memory cache for:
//   - Vector context retrieval results
//   - Frequently accessed configuration
//   - Temporary data storage
//   - Performance optimization
//
// # Core Components
//
// Cache Interface: Abstract caching operations
//   - Get: Retrieve value by key
//   - Set: Store value with optional TTL
//   - Delete: Remove value by key
//   - Clear: Remove all entries
//   - Size: Current number of entries
//
// MemoryCache: In-memory implementation
//   - LRU eviction when size limit reached
//   - TTL-based expiration
//   - Thread-safe concurrent access
//   - Configurable maximum size
//
// ContextCacheAdapter: Adapter for vector package
//   - Implements vector.ContextCache interface
//   - Bridges Cache interface to vector needs
//   - Simplifies integration
//
// # Design Decisions
//
// 1. LRU Eviction: Least recently used items evicted first because:
//   - Keeps frequently accessed data in cache
//   - Simple and predictable behavior
//   - Good hit rate for typical access patterns
//   - O(1) access and eviction with proper data structures
//
// 2. TTL Support: Time-based expiration provides:
//   - Automatic stale data removal
//   - Configurable freshness guarantees
//   - Memory management without manual cleanup
//   - Per-entry expiration control
//
// 3. Size Limits: Bounded memory usage prevents:
//   - Unbounded memory growth
//   - Out-of-memory errors
//   - Performance degradation
//   - Predictable resource usage
//
// 4. Thread-Safe: Mutex-based synchronization for:
//   - Safe concurrent access
//   - Consistent state
//   - Simple implementation
//   - Acceptable performance for MVP
//
// 5. In-Memory Only: No persistence because:
//   - Fast access (no I/O)
//   - Simple implementation
//   - Suitable for ephemeral data
//   - Can add persistence layer later
//
// # Usage Examples
//
// Basic cache operations:
//
//	cache := cache.NewMemoryCache(1000) // Max 1000 entries
//
//	// Store with TTL
//	cache.SetWithTTL("key", "value", 300) // 5 minutes
//
//	// Retrieve
//	if value, ok := cache.Get("key"); ok {
//	    fmt.Println("Cache hit:", value)
//	}
//
//	// Delete
//	cache.Delete("key")
//
// Vector context caching:
//
//	cache := cache.NewMemoryCache(500)
//	adapter := &cache.ContextCacheAdapter{Cache: cache}
//
//	ctxMgr := vector.NewContextManager(vector.ContextManagerConfig{
//	    Store:           store,
//	    Embedder:        embedder,
//	    Cache:           adapter,
//	    CacheTTLSeconds: 300,
//	})
//
// # Cache Key Strategy
//
// Effective cache keys should:
//   - Be unique per cached item
//   - Include all parameters affecting result
//   - Be deterministic (same input → same key)
//   - Be reasonably short
//
// Example for vector context:
//
//	key = fmt.Sprintf("ctx:%s:%s:%d", namespace, query, topK)
//
// # Eviction Policy
//
// When cache reaches size limit:
//  1. Find least recently used entry
//  2. Remove it from cache
//  3. Insert new entry
//  4. Update access order
//
// Access updates recency:
//   - Get() marks entry as recently used
//   - Set() marks entry as recently used
//   - Delete() removes from access order
//
// # TTL Behavior
//
// TTL (time-to-live) controls expiration:
//   - Set to 0: No expiration (cache until evicted)
//   - Set to N: Expire after N seconds
//   - Checked on Get(): Expired entries return cache miss
//   - Lazy cleanup: Expired entries removed on access
//
// # Performance Characteristics
//
//   - Get: O(1) average, O(n) worst case (cleanup)
//   - Set: O(1) average, O(1) worst case
//   - Delete: O(1) average
//   - Size: O(1)
//   - Memory: O(n) where n = number of entries
//
// # Thread Safety
//
// MemoryCache is fully thread-safe:
//   - Uses sync.RWMutex for concurrent access
//   - Reads can occur in parallel
//   - Writes are serialized
//   - Safe for use in HTTP handlers
//
// # Cache Hit Rate
//
// Typical hit rates by use case:
//   - Vector context: 70-80% (queries repeat in conversation)
//   - Configuration: 95%+ (rarely changes)
//   - Session data: 60-70% (depends on session length)
//
// Factors affecting hit rate:
//   - Cache size (larger = higher hit rate)
//   - TTL (longer = higher hit rate, but staler data)
//   - Access pattern (repeated queries = higher hit rate)
//   - Eviction policy (LRU works well for temporal locality)
//
// # Testing
//
// Comprehensive test coverage:
//   - memory_cache_test.go: Cache operations and eviction
//   - Tests TTL expiration
//   - Tests size limits and LRU eviction
//   - Tests concurrent access
//
// # Integration Points
//
// Cache integrates with:
//   - Vector package: Context retrieval caching
//   - Config package: Configuration value caching
//   - Agents: Session state caching
//
// # Monitoring
//
// Key metrics to track:
//   - Hit rate (hits / (hits + misses))
//   - Eviction rate
//   - Average entry size
//   - Cache size utilization
//   - TTL expiration rate
//
// # Best Practices
//
// 1. Size appropriately: Balance memory usage and hit rate
// 2. Set reasonable TTLs: Balance freshness and performance
// 3. Use specific keys: Avoid key collisions
// 4. Monitor hit rates: Adjust size/TTL based on metrics
// 5. Clear when needed: Reset cache on configuration changes
//
// # Future Enhancements
//
// - Distributed caching (Redis, Memcached)
// - Cache warming strategies
// - Adaptive TTL based on access patterns
// - Cache statistics and metrics
// - Write-through and write-behind caching
// - Cache partitioning for isolation
// - Compression for large values
// - Persistent cache for durability
package cache
