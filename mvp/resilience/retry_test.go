package resilience

import (
	"context"
	"errors"
	"testing"
	"time"

	"mvp/errhandling"
)

func TestRetryConfig_Do_Success(t *testing.T) {
	cfg := RetryConfig{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond, MaxDelay: 10 * time.Millisecond, BackoffMultiplier: 2}
	calls := 0
	err := cfg.Do(context.Background(), func() error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Errorf("expected success in 1 call, got err=%v calls=%d", err, calls)
	}
}

func TestRetryConfig_Do_NonRetryable(t *testing.T) {
	cfg := RetryConfig{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond, RetryIf: errhandling.IsRetryable}
	validationErr := errhandling.NewValidation("bad", nil)
	calls := 0
	err := cfg.Do(context.Background(), func() error {
		calls++
		return validationErr
	})
	if err != validationErr || calls != 1 {
		t.Errorf("expected no retry for validation, got err=%v calls=%d", err, calls)
	}
}

func TestRetryConfig_Do_RetryThenSuccess(t *testing.T) {
	cfg := RetryConfig{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond, MaxDelay: 5 * time.Millisecond, BackoffMultiplier: 2}
	calls := 0
	err := cfg.Do(context.Background(), func() error {
		calls++
		if calls < 2 {
			return errhandling.NewTimeout("timeout", nil)
		}
		return nil
	})
	if err != nil || calls != 2 {
		t.Errorf("expected success on 2nd attempt, got err=%v calls=%d", err, calls)
	}
}

func TestRetryConfig_Do_ContextCanceled(t *testing.T) {
	cfg := RetryConfig{MaxAttempts: 5, InitialDelay: 50 * time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := cfg.Do(ctx, func() error {
		calls++
		return errhandling.NewUnavailable("x", nil)
	})
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Errorf("expected context.Canceled after 1 call, got err=%v calls=%d", err, calls)
	}
}

func TestRetryConfigFromMillis(t *testing.T) {
	cfg := RetryConfigFromMillis(5, 200, 10000)
	if cfg.MaxAttempts != 5 || cfg.InitialDelay != 200*time.Millisecond || cfg.MaxDelay != 10*time.Second {
		t.Errorf("RetryConfigFromMillis: got %+v", cfg)
	}
}
