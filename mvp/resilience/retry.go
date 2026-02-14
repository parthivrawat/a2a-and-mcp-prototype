package resilience

import (
	"context"
	"math"
	"time"

	"mvp/errhandling"
)

// RetryConfig holds retry behavior: max attempts, initial delay, and backoff multiplier.
type RetryConfig struct {
	MaxAttempts     int           // Total attempts (1 = no retries). Default 3.
	InitialDelay    time.Duration // Delay after first failure. Default 100ms.
	MaxDelay        time.Duration // Cap on delay. Default 30s.
	BackoffMultiplier float64     // Multiplier per attempt (e.g. 2 = exponential). Default 2.
	// RetryIf returns true if err should be retried. If nil, uses errhandling.IsRetryable.
	RetryIf func(err error) bool
}

// DefaultRetryConfig returns a sensible default (3 attempts, 100ms initial, 2x backoff, max 30s).
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:       3,
		InitialDelay:      100 * time.Millisecond,
		MaxDelay:          30 * time.Second,
		BackoffMultiplier: 2,
		RetryIf:           errhandling.IsRetryable,
	}
}

// Do runs fn up to MaxAttempts times with exponential backoff on retryable errors.
// It stops on success, non-retryable error, context cancellation, or when max attempts are reached.
func (c RetryConfig) Do(ctx context.Context, fn func() error) error {
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 1
	}
	if c.InitialDelay <= 0 {
		c.InitialDelay = 100 * time.Millisecond
	}
	if c.MaxDelay <= 0 {
		c.MaxDelay = 30 * time.Second
	}
	if c.BackoffMultiplier <= 0 {
		c.BackoffMultiplier = 2
	}
	retryIf := c.RetryIf
	if retryIf == nil {
		retryIf = errhandling.IsRetryable
	}

	var lastErr error
	for attempt := 1; attempt <= c.MaxAttempts; attempt++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if attempt == c.MaxAttempts {
			return lastErr
		}
		if !retryIf(lastErr) {
			return lastErr
		}
		// Exponential backoff: delay * multiplier^(attempt-1), capped at MaxDelay
		nextDelay := time.Duration(float64(c.InitialDelay) * math.Pow(c.BackoffMultiplier, float64(attempt-1)))
		if nextDelay > c.MaxDelay {
			nextDelay = c.MaxDelay
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(nextDelay):
		}
	}
	return lastErr
}

// RetryConfigFromMillis builds RetryConfig from millisecond values (e.g. from config).
func RetryConfigFromMillis(maxAttempts, initialDelayMs, maxDelayMs int) RetryConfig {
	cfg := DefaultRetryConfig()
	if maxAttempts > 0 {
		cfg.MaxAttempts = maxAttempts
	}
	if initialDelayMs > 0 {
		cfg.InitialDelay = time.Duration(initialDelayMs) * time.Millisecond
	}
	if maxDelayMs > 0 {
		cfg.MaxDelay = time.Duration(maxDelayMs) * time.Millisecond
	}
	return cfg
}
