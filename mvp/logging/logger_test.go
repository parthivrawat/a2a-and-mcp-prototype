package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNew_LevelFilter(t *testing.T) {
	var buf bytes.Buffer
	logger := New(Config{Level: "warn", Format: "json", Output: &buf})
	logger.Debug("should not appear")
	logger.Info("should not appear")
	logger.Warn("warn message")
	logger.Error("error message")
	out := buf.String()
	if strings.Contains(out, "should not appear") {
		t.Error("debug/info should be filtered out")
	}
	if !strings.Contains(out, "warn message") || !strings.Contains(out, "error message") {
		t.Error("warn and error should appear")
	}
}

func TestWithRequestID(t *testing.T) {
	ctx := context.Background()
	if RequestIDFromContext(ctx) != "" {
		t.Error("empty context should have no request id")
	}
	ctx = WithRequestID(ctx, "req-123")
	if RequestIDFromContext(ctx) != "req-123" {
		t.Error("request id should be in context")
	}
}

func TestLogRequest_Structured(t *testing.T) {
	var buf bytes.Buffer
	logger := New(Config{Level: "info", Format: "json", Output: &buf, IncludeRequestID: true})
	ctx := WithRequestID(context.Background(), "rid-1")
	logger.LogRequest(ctx, "GET", "/health", 200, 5*time.Millisecond)
	var m map[string]any
	if err := json.NewDecoder(strings.NewReader(strings.TrimSpace(buf.String()))).Decode(&m); err != nil {
		t.Fatalf("log line should be valid JSON: %v", err)
	}
	if m["method"] != "GET" || m["path"] != "/health" || m["status"] != float64(200) {
		t.Errorf("unexpected fields: %v", m)
	}
	if m["request_id"] != "rid-1" {
		t.Errorf("request_id should be present: %v", m["request_id"])
	}
}
