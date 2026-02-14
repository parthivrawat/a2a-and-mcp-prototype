// Package logging provides structured logging with level, format, request ID tracking, and performance logging.
package logging

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

// Level is the minimum level to log (debug=0, info=1, warn=2, error=3).
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func parseLevel(s string) Level {
	switch strings.ToLower(s) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// Config for the structured logger.
type Config struct {
	Level             string // debug, info, warn, error
	Format            string // json, text
	IncludeRequestID  bool
	Output            io.Writer
}

// Logger writes structured logs with level filtering and optional request ID.
type Logger struct {
	level            Level
	format           string
	includeRequestID bool
	*slog.Logger
}

// New creates a Logger from config. If Output is nil, os.Stderr is used.
func New(cfg Config) *Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stderr
	}
	level := parseLevel(cfg.Level)
	var handler slog.Handler
	switch strings.ToLower(cfg.Format) {
	case "json":
		handler = slog.NewJSONHandler(cfg.Output, &slog.HandlerOptions{Level: slogLevel(level)})
	default:
		handler = slog.NewTextHandler(cfg.Output, &slog.HandlerOptions{Level: slogLevel(level)})
	}
	return &Logger{
		level:            level,
		format:           cfg.Format,
		includeRequestID: cfg.IncludeRequestID,
		Logger:           slog.New(handler),
	}
}

func slogLevel(l Level) slog.Level {
	switch l {
	case LevelDebug:
		return slog.LevelDebug
	case LevelInfo:
		return slog.LevelInfo
	case LevelWarn:
		return slog.LevelWarn
	case LevelError:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// RequestIDKey is the context key for request ID.
type requestIDKey struct{}

// WithRequestID returns a context that carries the given request ID.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// RequestIDFromContext returns the request ID from context or empty string.
func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey{}).(string); ok {
		return v
	}
	return ""
}

// WithRequestID returns a logger that includes request_id in all log attributes when IncludeRequestID is true.
func (l *Logger) WithRequestID(ctx context.Context) *Logger {
	if !l.includeRequestID {
		return l
	}
	rid := RequestIDFromContext(ctx)
	if rid == "" {
		return l
	}
	return &Logger{
		level:            l.level,
		format:           l.format,
		includeRequestID: l.includeRequestID,
		Logger:           l.Logger.With("request_id", rid),
	}
}

// With returns a logger that includes the given attributes.
func (l *Logger) With(args ...any) *Logger {
	return &Logger{
		level:            l.level,
		format:           l.format,
		includeRequestID: l.includeRequestID,
		Logger:           l.Logger.With(args...),
	}
}

// Keyvals converts alternating key, value pairs into a slice for slog.
func Keyvals(keyvals ...any) []any { return keyvals }

// LogRequest logs an HTTP request with method, path, request_id (if in ctx), and duration_ms (performance logging).
func (l *Logger) LogRequest(ctx context.Context, method, path string, statusCode int, duration time.Duration, keyvals ...any) {
	attrs := []any{"method", method, "path", path, "status", statusCode, "duration_ms", duration.Milliseconds()}
	if l.includeRequestID {
		if rid := RequestIDFromContext(ctx); rid != "" {
			attrs = append(attrs, "request_id", rid)
		}
	}
	attrs = append(attrs, keyvals...)
	if statusCode >= 500 {
		l.Error("request_completed", attrs...)
	} else if statusCode >= 400 {
		l.Warn("request_completed", attrs...)
	} else {
		l.Info("request_completed", attrs...)
	}
}

// LogOperation logs a named operation with duration (performance logging).
func (l *Logger) LogOperation(ctx context.Context, operation string, duration time.Duration, err error, keyvals ...any) {
	attrs := []any{"operation", operation, "duration_ms", duration.Milliseconds()}
	if l.includeRequestID {
		if rid := RequestIDFromContext(ctx); rid != "" {
			attrs = append(attrs, "request_id", rid)
		}
	}
	if err != nil {
		attrs = append(attrs, "error", err.Error())
	}
	attrs = append(attrs, keyvals...)
	if err != nil {
		l.Error(operation+"_completed", attrs...)
	} else {
		l.Info(operation+"_completed", attrs...)
	}
}

// Adapter implements agents.Logger and errhandling.ErrorLogger so existing code can use the structured logger.
type Adapter struct {
	*Logger
	Prefix string
}

// Info implements agents.Logger / ErrorLogger.
func (a *Adapter) Info(msg string, keyvals ...any) {
	a.Logger.Info(msg, keyvals...)
}

// Error implements agents.Logger / ErrorLogger.
func (a *Adapter) Error(msg string, keyvals ...any) {
	a.Logger.Error(msg, keyvals...)
}

// Debug implements agents.Logger / ErrorLogger.
func (a *Adapter) Debug(msg string, keyvals ...any) {
	a.Logger.Debug(msg, keyvals...)
}

// Warn implements agents.Logger / ErrorLogger.
func (a *Adapter) Warn(msg string, keyvals ...any) {
	a.Logger.Warn(msg, keyvals...)
}

// ToKeyvals flattens keyvals for logging; odd length appends last value with key "extra".
func ToKeyvals(keyvals ...any) []any {
	if len(keyvals)%2 != 0 {
		keyvals = append(keyvals, "extra")
	}
	return keyvals
}

// StructuredMap returns a map suitable for JSON encoding from keyvals (pairs).
func StructuredMap(keyvals ...any) map[string]any {
	m := make(map[string]any)
	for i := 0; i+1 < len(keyvals); i += 2 {
		k, ok := keyvals[i].(string)
		if !ok {
			k = fmt.Sprint(keyvals[i])
		}
		m[k] = keyvals[i+1]
	}
	return m
}

// MarshalJSON keyvals to a JSON object string (for text format consistency).
func MarshalKeyvals(keyvals ...any) string {
	m := StructuredMap(keyvals...)
	b, _ := json.Marshal(m)
	return string(b)
}
