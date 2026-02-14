package resilience

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// CircuitState represents the circuit breaker state.
type CircuitState int32

const (
	StateClosed   CircuitState = iota // Normal; requests pass through
	StateOpen                        // Failing; requests fail immediately
	StateHalfOpen                    // Testing; limited requests allowed
)

func (s CircuitState) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half_open"
	default:
		return "unknown"
	}
}

// CircuitBreakerConfig configures the circuit breaker.
type CircuitBreakerConfig struct {
	FailureThreshold   uint          // Failures before opening. Default 5.
	SuccessThreshold   uint          // Successes in half-open before closing. Default 1.
	OpenTimeout       time.Duration  // How long to stay open before half-open. Default 30s.
	HalfOpenMaxCalls  uint          // Max concurrent calls in half-open. Default 1.
}

// DefaultCircuitBreakerConfig returns sensible defaults.
func DefaultCircuitBreakerConfig() CircuitBreakerConfig {
	return CircuitBreakerConfig{
		FailureThreshold:  5,
		SuccessThreshold:  1,
		OpenTimeout:       30 * time.Second,
		HalfOpenMaxCalls:  1,
	}
}

// CircuitBreaker implements the circuit breaker pattern to prevent cascade failures.
type CircuitBreaker struct {
	cfg     CircuitBreakerConfig
	state   int32 // CircuitState
	failures uint32
	successes uint32
	openAt   int64 // unix nano when opened
	halfOpen int32 // count of in-flight calls in half-open
	mu      sync.Mutex
}

// NewCircuitBreaker creates a circuit breaker with the given config.
func NewCircuitBreaker(cfg CircuitBreakerConfig) *CircuitBreaker {
	if cfg.FailureThreshold == 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.SuccessThreshold == 0 {
		cfg.SuccessThreshold = 1
	}
	if cfg.OpenTimeout <= 0 {
		cfg.OpenTimeout = 30 * time.Second
	}
	if cfg.HalfOpenMaxCalls == 0 {
		cfg.HalfOpenMaxCalls = 1
	}
	return &CircuitBreaker{cfg: cfg, state: int32(StateClosed)}
}

// State returns the current circuit state.
func (cb *CircuitBreaker) State() CircuitState {
	return CircuitState(atomic.LoadInt32(&cb.state))
}

// Healthy returns true when the circuit is closed and can accept calls (for health check integration).
func (cb *CircuitBreaker) Healthy() bool {
	return cb.State() == StateClosed
}

// Failures returns the current failure count (in closed state).
func (cb *CircuitBreaker) Failures() uint32 {
	return atomic.LoadUint32(&cb.failures)
}

// Do runs fn through the circuit breaker. If the circuit is open, returns ErrCircuitOpen
// without calling fn. On failure it records the failure and may open the circuit.
func (cb *CircuitBreaker) Do(ctx context.Context, fn func() error) error {
	if err := cb.beforeCall(); err != nil {
		return err
	}
	defer cb.afterCall()

	err := fn()
	if err != nil {
		cb.recordFailure()
		return err
	}
	cb.recordSuccess()
	return nil
}

func (cb *CircuitBreaker) beforeCall() error {
	state := CircuitState(atomic.LoadInt32(&cb.state))
	switch state {
	case StateClosed:
		return nil
	case StateOpen:
		cb.mu.Lock()
		openAt := cb.openAt
		cb.mu.Unlock()
		if time.Since(time.Unix(0, openAt)) >= cb.cfg.OpenTimeout {
			atomic.StoreInt32(&cb.state, int32(StateHalfOpen))
			atomic.StoreUint32(&cb.successes, 0)
			// fall through to half-open
		} else {
			return ErrCircuitOpen
		}
		fallthrough
	case StateHalfOpen:
		n := atomic.AddInt32(&cb.halfOpen, 1)
		defer atomic.AddInt32(&cb.halfOpen, -1)
		if n > int32(cb.cfg.HalfOpenMaxCalls) {
			return ErrCircuitOpen
		}
		return nil
	default:
		return nil
	}
}

func (cb *CircuitBreaker) afterCall() {}

func (cb *CircuitBreaker) recordFailure() {
	state := CircuitState(atomic.LoadInt32(&cb.state))
	switch state {
	case StateClosed:
		n := atomic.AddUint32(&cb.failures, 1)
		if n >= uint32(cb.cfg.FailureThreshold) {
			cb.mu.Lock()
			cb.openAt = time.Now().UnixNano()
			cb.mu.Unlock()
			atomic.StoreInt32(&cb.state, int32(StateOpen))
			atomic.StoreUint32(&cb.failures, 0)
		}
	case StateHalfOpen:
		cb.mu.Lock()
		cb.openAt = time.Now().UnixNano()
		cb.mu.Unlock()
		atomic.StoreInt32(&cb.state, int32(StateOpen))
		atomic.StoreUint32(&cb.successes, 0)
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	state := CircuitState(atomic.LoadInt32(&cb.state))
	if state == StateClosed {
		atomic.StoreUint32(&cb.failures, 0)
		return
	}
	if state == StateHalfOpen {
		n := atomic.AddUint32(&cb.successes, 1)
		if n >= uint32(cb.cfg.SuccessThreshold) {
			atomic.StoreInt32(&cb.state, int32(StateClosed))
			atomic.StoreUint32(&cb.successes, 0)
			atomic.StoreUint32(&cb.failures, 0)
		}
	}
}

// ErrCircuitOpen is returned when the circuit is open and the call is rejected.
var ErrCircuitOpen = &CircuitOpenError{}

// CircuitOpenError indicates the circuit breaker is open.
type CircuitOpenError struct{}

func (e *CircuitOpenError) Error() string { return "circuit breaker is open" }
