package security

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimitHeaderLimit is the response header for max requests per window.
const RateLimitHeaderLimit = "X-RateLimit-Limit"

// RateLimitHeaderRemaining is the response header for remaining requests in current window.
const RateLimitHeaderRemaining = "X-RateLimit-Remaining"

// RateLimitHeaderReset is the response header for seconds until the bucket refills (optional).
const RateLimitHeaderReset = "X-RateLimit-Reset"

// RetryAfterHeader is set when the client is rate limited (seconds to wait).
const RetryAfterHeader = "Retry-After"

// RateLimitConfig configures the token bucket rate limiter.
type RateLimitConfig struct {
	RPS   int // requests per second (sustained)
	Burst int // max burst size
}

// TokenBucket implements a per-key token bucket. Safe for concurrent use.
type TokenBucket struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rps      float64
	burst    int
	interval time.Duration
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewTokenBucket creates a token bucket rate limiter. refillRate is tokens per second, burst is max tokens.
func NewTokenBucket(refillRate int, burst int) *TokenBucket {
	if refillRate <= 0 {
		refillRate = 100
	}
	if burst <= 0 {
		burst = 150
	}
	return &TokenBucket{
		buckets:  make(map[string]*bucket),
		rps:      float64(refillRate),
		burst:    burst,
		interval: time.Second,
	}
}

// Allow consumes one token for key. Returns true if allowed, false if rate limited.
func (tb *TokenBucket) Allow(key string) (allowed bool, remaining int, resetIn time.Duration) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	now := time.Now()
	b, ok := tb.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(tb.burst) - 1, last: now}
		tb.buckets[key] = b
		return true, tb.burst - 1, tb.interval
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * tb.rps
	if b.tokens > float64(tb.burst) {
		b.tokens = float64(tb.burst)
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		rem := int(b.tokens)
		if rem < 0 {
			rem = 0
		}
		return true, rem, time.Duration((1-b.tokens)/tb.rps*1e9) * time.Nanosecond
	}
	// Reset in: time until one token is available
	resetIn = time.Duration((1-b.tokens)/tb.rps*1e9) * time.Nanosecond
	return false, 0, resetIn
}

// ClientKey extracts a client identifier from the request (IP or X-Forwarded-For).
func ClientKey(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// First value is the client (rest are proxies)
		if idx := strings.Index(xff, ","); idx != -1 {
			xff = xff[:idx]
		}
		return strings.TrimSpace(xff)
	}
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		addr = addr[:idx]
	}
	return addr
}

// RateLimit returns middleware that limits requests per client using a token bucket.
// When rate limited, responds with 429 and Retry-After header.
func RateLimit(tb *TokenBucket) func(http.Handler) http.Handler {
	if tb == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := ClientKey(r)
			allowed, remaining, resetIn := tb.Allow(key)
			w.Header().Set(RateLimitHeaderLimit, strInt(tb.burst))
			w.Header().Set(RateLimitHeaderRemaining, strInt(remaining))
			w.Header().Set(RateLimitHeaderReset, strInt(int(resetIn.Seconds())))
			if !allowed {
				w.Header().Set(RetryAfterHeader, strInt(max(1, int(resetIn.Seconds()))))
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func strInt(n int) string { return strconv.Itoa(n) }

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
