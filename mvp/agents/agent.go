// Package agents - Agent interface and base implementation.
package agents

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

var ErrAgentNotRunning = errors.New("agent is not running")

// Logger provides basic logging for agents. Can be replaced with a structured logger.
type Logger interface {
	Info(msg string, keyvals ...any)
	Error(msg string, keyvals ...any)
	Debug(msg string, keyvals ...any)
	Warn(msg string, keyvals ...any)
}

// StdLogger adapts the standard log package to Logger.
type StdLogger struct {
	Prefix string
}

func (s *StdLogger) Info(msg string, keyvals ...any)  { log.Println("[INFO] "+s.Prefix+msg, keyvals) }
func (s *StdLogger) Error(msg string, keyvals ...any) { log.Println("[ERROR] "+s.Prefix+msg, keyvals) }
func (s *StdLogger) Debug(msg string, keyvals ...any) { log.Println("[DEBUG] "+s.Prefix+msg, keyvals) }
func (s *StdLogger) Warn(msg string, keyvals ...any)  { log.Println("[WARN] "+s.Prefix+msg, keyvals) }

// Agent is the common interface for all agents (orchestrator and specialized).
type Agent interface {
	Name() string
	Capabilities() []string
	Start() error
	Stop() error
	Running() bool
	ProcessQuery(ctx context.Context, query *Query) (*Response, error)
	Health(ctx context.Context) error
}

// Query represents an incoming user or A2A query.
type Query struct {
	Text       string
	SessionID  string
	Metadata   map[string]string
}

// Response represents an agent's response.
type Response struct {
	Text   string
	Status string // e.g. "completed", "failed", "in_progress"
	Error  string
}

// Base provides common agent fields and lifecycle. Embed in concrete agents.
type Base struct {
	mu           sync.RWMutex
	name         string
	endpoint     string
	capabilities []string
	logger       Logger
	running      bool
	startedAt    time.Time
}

// NewBase creates a base agent with the given name, endpoint, capabilities, and logger.
func NewBase(name, endpoint string, capabilities []string, logger Logger) *Base {
	if logger == nil {
		logger = &StdLogger{Prefix: "[" + name + "] "}
	}
	return &Base{
		name:         name,
		endpoint:     endpoint,
		capabilities: capabilities,
		logger:       logger,
	}
}

// Name returns the agent name.
func (b *Base) Name() string { return b.name }

// Endpoint returns the agent endpoint.
func (b *Base) Endpoint() string { return b.endpoint }

// Capabilities returns the list of capability strings.
func (b *Base) Capabilities() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if len(b.capabilities) == 0 {
		return nil
	}
	out := make([]string, len(b.capabilities))
	copy(out, b.capabilities)
	return out
}

// Logger returns the agent's logger.
func (b *Base) Logger() Logger { return b.logger }

// Running returns whether the agent is started.
func (b *Base) Running() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.running
}

// Start marks the agent as running and logs startup.
func (b *Base) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running {
		return nil
	}
	b.running = true
	b.startedAt = time.Now()
	b.logger.Info("agent_started", "agent", b.name, "endpoint", b.endpoint)
	return nil
}

// Stop marks the agent as stopped and logs shutdown.
func (b *Base) Stop() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.running {
		return nil
	}
	b.running = false
	uptime := time.Since(b.startedAt).Milliseconds()
	b.logger.Info("agent_stopped", "agent", b.name, "uptime_ms", uptime)
	return nil
}

// Health checks that the agent is running. Override in concrete agents for deeper checks.
func (b *Base) Health(ctx context.Context) error {
	if !b.Running() {
		return ErrAgentNotRunning
	}
	return nil
}
