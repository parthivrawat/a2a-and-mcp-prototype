package resilience

import (
	"context"
	"errors"
	"time"

	"mvp/errhandling"
)

// TimeoutConfig holds timeout values for operations. All zero means use defaults.
type TimeoutConfig struct {
	// Request is the overall request/timeout (e.g. HTTP request).
	Request time.Duration
	// MCP is timeout for MCP tool invocations or client calls.
	MCP time.Duration
	// Agent is timeout for agent-to-agent or delegate calls.
	Agent time.Duration
	// Enrich is timeout for context enrichment (vector lookup, etc.).
	Enrich time.Duration
}

// DefaultTimeoutConfig returns sensible defaults (30s request, 15s MCP/agent, 5s enrich).
func DefaultTimeoutConfig() TimeoutConfig {
	return TimeoutConfig{
		Request: 30 * time.Second,
		MCP:     15 * time.Second,
		Agent:   15 * time.Second,
		Enrich:  5 * time.Second,
	}
}

// WithRequestTimeout returns a context that is cancelled after cfg.Request (or parent).
func (c TimeoutConfig) WithRequestTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	d := c.Request
	if d <= 0 {
		d = 30 * time.Second
	}
	return context.WithTimeout(ctx, d)
}

// WithMCPTimeout returns a context that is cancelled after cfg.MCP (or parent).
func (c TimeoutConfig) WithMCPTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	d := c.MCP
	if d <= 0 {
		d = 15 * time.Second
	}
	return context.WithTimeout(ctx, d)
}

// WithAgentTimeout returns a context that is cancelled after cfg.Agent (or parent).
func (c TimeoutConfig) WithAgentTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	d := c.Agent
	if d <= 0 {
		d = 15 * time.Second
	}
	return context.WithTimeout(ctx, d)
}

// WithEnrichTimeout returns a context that is cancelled after cfg.Enrich (or parent).
func (c TimeoutConfig) WithEnrichTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	d := c.Enrich
	if d <= 0 {
		d = 5 * time.Second
	}
	return context.WithTimeout(ctx, d)
}

// TimeoutConfigFromMillis builds TimeoutConfig from millisecond values (e.g. config).
func TimeoutConfigFromMillis(requestMs, mcpMs, agentMs, enrichMs int) TimeoutConfig {
	cfg := DefaultTimeoutConfig()
	if requestMs > 0 {
		cfg.Request = time.Duration(requestMs) * time.Millisecond
	}
	if mcpMs > 0 {
		cfg.MCP = time.Duration(mcpMs) * time.Millisecond
	}
	if agentMs > 0 {
		cfg.Agent = time.Duration(agentMs) * time.Millisecond
	}
	if enrichMs > 0 {
		cfg.Enrich = time.Duration(enrichMs) * time.Millisecond
	}
	return cfg
}

// ValidateTimeoutConfig checks that timeouts are within allowed bounds.
// Returns an error suitable for config validation.
func ValidateTimeoutConfig(c TimeoutConfig) error {
	const minMs, maxMs = 100, 300000 // 100ms to 5min
	check := func(d time.Duration, name string) error {
		if d <= 0 {
			return nil
		}
		ms := d.Milliseconds()
		if ms < minMs {
			return errhandling.NewValidation(name+" timeout too small", nil)
		}
		if ms > maxMs {
			return errhandling.NewValidation(name+" timeout too large", nil)
		}
		return nil
	}
	if err := check(c.Request, "request"); err != nil {
		return err
	}
	if err := check(c.MCP, "mcp"); err != nil {
		return err
	}
	if err := check(c.Agent, "agent"); err != nil {
		return err
	}
	return check(c.Enrich, "enrich")
}

// IsTimeoutError returns true if the error is due to context deadline exceeded or classified as timeout.
func IsTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errhandling.KindOf(err) == errhandling.KindTimeout {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}
