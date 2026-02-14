// Package agents - test utilities and mocks for unit tests.
package agents

import (
	"context"
	"sync"
	"testing"

	"mvp/mcp"
)

// MockLogger records log calls for assertions. Safe for concurrent use.
type MockLogger struct {
	mu        sync.Mutex
	InfoCalls []LogCall
	ErrCalls  []LogCall
	DebugCalls []LogCall
	WarnCalls []LogCall
}

// LogCall holds one log invocation (msg + keyvals).
type LogCall struct {
	Msg     string
	KeyVals []any
}

func (m *MockLogger) Info(msg string, keyvals ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.InfoCalls = append(m.InfoCalls, LogCall{Msg: msg, KeyVals: keyvals})
}

func (m *MockLogger) Error(msg string, keyvals ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ErrCalls = append(m.ErrCalls, LogCall{Msg: msg, KeyVals: keyvals})
}

func (m *MockLogger) Debug(msg string, keyvals ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.DebugCalls = append(m.DebugCalls, LogCall{Msg: msg, KeyVals: keyvals})
}

func (m *MockLogger) Warn(msg string, keyvals ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.WarnCalls = append(m.WarnCalls, LogCall{Msg: msg, KeyVals: keyvals})
}

// MockQueryEnricher implements QueryEnricher for tests. Returns predefined enriched text or error.
type MockQueryEnricher struct {
	Enriched string
	Err      error
}

func (m *MockQueryEnricher) EnrichForLLM(ctx context.Context, query string, topK int, namespace string) (string, error) {
	if m.Err != nil {
		return "", m.Err
	}
	if m.Enriched != "" {
		return m.Enriched, nil
	}
	return query, nil
}

// MockEventEmitter records emitted events for assertion.
type MockEventEmitter struct {
	mu     sync.Mutex
	events []mcp.StreamEvent
}

func (m *MockEventEmitter) Emit(event mcp.StreamEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, event)
}

func (m *MockEventEmitter) Events() []mcp.StreamEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]mcp.StreamEvent, len(m.events))
	copy(out, m.events)
	return out
}

func (m *MockEventEmitter) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = nil
}

// NewTestBase creates a Base agent suitable for tests (with optional logger).
func NewTestBase(t *testing.T, name, endpoint string, caps []string, logger Logger) *Base {
	t.Helper()
	if logger == nil {
		logger = &MockLogger{}
	}
	return NewBase(name, endpoint, caps, logger)
}
