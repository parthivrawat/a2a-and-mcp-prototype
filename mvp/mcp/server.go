package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// InvokeObserver is called after each tool invocation with tool name, duration, and error (if any).
// Used for metrics and logging.
type InvokeObserver func(toolName string, duration time.Duration, err error)

// InvokeRunnerFunc optionally wraps tool invocation with timeout, retry, or circuit breaker.
// When set on Server, handleInvoke uses it instead of calling tool.Invoke directly.
type InvokeRunnerFunc func(ctx context.Context, tool Tool, args map[string]any) ([]ContentItem, bool, error)

// Server exposes MCP endpoints: /mcp/init, /mcp/tools, /mcp/invoke, and optional GET /mcp/events (SSE).
// Protocol version handling: supports 2024-11-05; rejects unknown versions.
type Server struct {
	Registry *Registry
	// ServerName and ServerVersion are used in init result.
	ServerName    string
	ServerVersion string
	// Hub is optional; when set, GET /mcp/events streams SSE and tool invocations emit events.
	Hub *Hub
	// InvokeTimeout limits each tool invocation. If > 0, request context is bounded by this.
	InvokeTimeout time.Duration
	// InvokeRunner optionally wraps invocation (e.g. retry + circuit breaker). If set, InvokeTimeout is applied before calling Runner.
	InvokeRunner InvokeRunnerFunc
	// InvokeObserver is called after each tool invocation (for metrics/logging).
	InvokeObserver InvokeObserver
}

// NewServer creates an MCP server with the given tool registry.
func NewServer(reg *Registry) *Server {
	return &Server{
		Registry:      reg,
		ServerName:    "mvp-mcp",
		ServerVersion: "1.0.0",
	}
}

// Handler returns an http.Handler that serves MCP endpoints.
// Routes:
//   - POST /mcp/init  — initialize (protocol version + capabilities)
//   - GET  /mcp/tools — list tools (optional query: cursor, limit)
//   - POST /mcp/invoke — invoke a tool by name with arguments
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mcp/init", s.handleInit)
	mux.HandleFunc("GET /mcp/tools", s.handleTools)
	mux.HandleFunc("POST /mcp/invoke", s.handleInvoke)
	if s.Hub != nil {
		mux.HandleFunc("GET /mcp/events", s.Hub.HandleSSE)
	}
	return mux
}

func (s *Server) handleInit(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var params InitParams
	if err := json.NewDecoder(req.Body).Decode(&params); err != nil {
		s.writeError(w, -32700, "Parse error", nil)
		return
	}
	// Protocol version handling: accept only supported version
	if params.ProtocolVersion != ProtocolVersion {
		s.writeError(w, -32602, "Unsupported protocol version", map[string]any{
			"supported": []string{ProtocolVersion},
			"requested": params.ProtocolVersion,
		})
		return
	}
	result := InitResult{
		ProtocolVersion: ProtocolVersion,
		Capabilities: InitCapabilities{
			Tools: &ToolsCapability{ListChanged: true},
		},
		ServerInfo: ServerInfo{
			Name:    s.ServerName,
			Version: s.ServerVersion,
		},
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) handleTools(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cursor := req.URL.Query().Get("cursor")
	limit := 0
	if l := req.URL.Query().Get("limit"); l != "" {
		if n, _ := parseInt(l); n > 0 {
			limit = n
		}
	}
	if limit <= 0 {
		limit = 100
	}
	tools, nextCursor := s.Registry.ListWithCursor(cursor, limit)
	result := ToolsListResult{Tools: tools, NextCursor: nextCursor}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) handleInvoke(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var params ToolCallParams
	if err := json.NewDecoder(req.Body).Decode(&params); err != nil {
		s.writeError(w, -32700, "Parse error", nil)
		return
	}
	if params.Name == "" {
		s.writeError(w, -32602, "Missing tool name", nil)
		return
	}
	tool, ok := s.Registry.Get(params.Name)
	if !ok {
		s.writeError(w, -32602, "Unknown tool: "+params.Name, nil)
		return
	}
	if params.Arguments == nil {
		params.Arguments = make(map[string]any)
	}

	if s.Hub != nil {
		s.Hub.Emit(StreamEvent{
			Type: EventToolCall,
			Data: map[string]any{
				"tool":      params.Name,
				"arguments": params.Arguments,
			},
		})
	}

	ctx := req.Context()
	if s.InvokeTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.InvokeTimeout)
		defer cancel()
	}
	start := time.Now()
	var content []ContentItem
	var isErr bool
	var err error
	if s.InvokeRunner != nil {
		content, isErr, err = s.InvokeRunner(ctx, tool, params.Arguments)
	} else {
		content, isErr, err = tool.Invoke(ctx, params.Arguments)
	}
	duration := time.Since(start)
	if s.InvokeObserver != nil {
		s.InvokeObserver(params.Name, duration, err)
	}
	if err != nil {
		if s.Hub != nil {
			s.Hub.Emit(StreamEvent{
				Type: EventError,
				Data: map[string]any{"tool": params.Name, "error": err.Error()},
			})
		}
		s.writeError(w, -32603, "Tool execution failed: "+err.Error(), nil)
		return
	}

	if s.Hub != nil {
		s.Hub.Emit(StreamEvent{
			Type: EventResult,
			Data: map[string]any{
				"tool":    params.Name,
				"isError": isErr,
				"content": content,
			},
		})
	}

	result := ToolCallResult{Content: content, IsError: isErr}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) writeError(w http.ResponseWriter, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	status := http.StatusBadRequest
	if code == -32603 {
		status = http.StatusInternalServerError
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		JSONRPC string `json:"jsonrpc"`
		Error   struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Data    any    `json:"data,omitempty"`
		} `json:"error"`
	}{
		JSONRPC: "2.0",
		Error:   struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Data    any    `json:"data,omitempty"`
		}{Code: code, Message: message, Data: data},
	})
}

func parseInt(s string) (int, error) {
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("invalid number")
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}
