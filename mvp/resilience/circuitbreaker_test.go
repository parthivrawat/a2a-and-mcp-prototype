package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_ClosedThenOpen(t *testing.T) {
	cfg := CircuitBreakerConfig{
		FailureThreshold: 3,
		SuccessThreshold: 1,
		OpenTimeout:      100 * time.Millisecond,
		HalfOpenMaxCalls: 1,
	}
	cb := NewCircuitBreaker(cfg)
	ctx := context.Background()
	if cb.State() != StateClosed {
		t.Fatalf("initial state should be closed, got %s", cb.State())
	}
	// 3 failures -> open
	for i := 0; i < 3; i++ {
		_ = cb.Do(ctx, func() error { return errors.New("fail") })
	}
	if cb.State() != StateOpen {
		t.Errorf("after 3 failures expected open, got %s", cb.State())
	}
	// next call fails immediately without running fn
	called := false
	err := cb.Do(ctx, func() error { called = true; return nil })
	if !errors.Is(err, ErrCircuitOpen) || called {
		t.Errorf("expected ErrCircuitOpen and fn not called, got err=%v called=%v", err, called)
	}
}

func TestCircuitBreaker_HalfOpenRecovery(t *testing.T) {
	cfg := CircuitBreakerConfig{
		FailureThreshold:  2,
		SuccessThreshold:  1,
		OpenTimeout:       20 * time.Millisecond,
		HalfOpenMaxCalls:  1,
	}
	cb := NewCircuitBreaker(cfg)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		_ = cb.Do(ctx, func() error { return errors.New("fail") })
	}
	if cb.State() != StateOpen {
		t.Fatalf("expected open, got %s", cb.State())
	}
	time.Sleep(25 * time.Millisecond)
	err := cb.Do(ctx, func() error { return nil })
	if err != nil {
		t.Fatalf("half-open call should succeed: %v", err)
	}
	if cb.State() != StateClosed {
		t.Errorf("after success in half-open expected closed, got %s", cb.State())
	}
}

func TestCircuitBreaker_State(t *testing.T) {
	cb := NewCircuitBreaker(DefaultCircuitBreakerConfig())
	if cb.State() != StateClosed {
		t.Errorf("default state should be closed, got %s", cb.State())
	}
}

func TestErrCircuitOpen(t *testing.T) {
	if ErrCircuitOpen.Error() != "circuit breaker is open" {
		t.Errorf("unexpected error message: %q", ErrCircuitOpen.Error())
	}
}
