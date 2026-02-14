package resilience

import (
	"context"
	"testing"
	"time"
)

func TestTimeoutConfig_WithRequestTimeout(t *testing.T) {
	cfg := TimeoutConfig{Request: 10 * time.Millisecond}
	ctx, cancel := cfg.WithRequestTimeout(context.Background())
	defer cancel()
	select {
	case <-ctx.Done():
		// good
	case <-time.After(50 * time.Millisecond):
		t.Error("context should be done within 50ms")
	}
}

func TestTimeoutConfigFromMillis(t *testing.T) {
	cfg := TimeoutConfigFromMillis(5000, 3000, 2000, 1000)
	if cfg.Request != 5*time.Second || cfg.MCP != 3*time.Second || cfg.Agent != 2*time.Second || cfg.Enrich != 1*time.Second {
		t.Errorf("TimeoutConfigFromMillis: got Request=%v MCP=%v Agent=%v Enrich=%v", cfg.Request, cfg.MCP, cfg.Agent, cfg.Enrich)
	}
}

func TestValidateTimeoutConfig(t *testing.T) {
	if err := ValidateTimeoutConfig(DefaultTimeoutConfig()); err != nil {
		t.Errorf("default config should be valid: %v", err)
	}
	bad := TimeoutConfig{Request: 50 * time.Millisecond}
	if err := ValidateTimeoutConfig(bad); err == nil {
		t.Error("request timeout 50ms should be invalid (min 100ms)")
	}
}

func TestIsTimeoutError(t *testing.T) {
	if IsTimeoutError(nil) {
		t.Error("nil should not be timeout")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()
	<-ctx.Done()
	if !IsTimeoutError(ctx.Err()) {
		t.Error("context.DeadlineExceeded should be timeout")
	}
}
