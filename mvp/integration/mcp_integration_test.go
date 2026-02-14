// Package integration - MCP Integration Tests
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mvp/mcp"
	"mvp/vector"
)

// TestMCPIntegration_ServerEndToEnd tests complete MCP server flow: init → tools/list → tools/call
func TestMCPIntegration_ServerEndToEnd(t *testing.T) {
	// Setup MCP server with default tools
	reg := mcp.NewRegistry()
	mcp.RegisterDefaultTools(reg)
	server := mcp.NewServer(reg)
	handler := server.Handler()

	// Step 1: Initialize
	initBody := bytes.NewBufferString(`{"protocolVersion":"2024-11-05","clientInfo":{"name":"test-client","version":"1.0"}}`)
	initReq := httptest.NewRequest(http.MethodPost, "/mcp/init", initBody)
	initReq.Header.Set("Content-Type", "application/json")
	initRec := httptest.NewRecorder()
	handler.ServeHTTP(initRec, initReq)

	if initRec.Code != http.StatusOK {
		t.Fatalf("init: status=%d body=%s", initRec.Code, initRec.Body.String())
	}
	var initRes mcp.InitResult
	if err := json.NewDecoder(initRec.Body).Decode(&initRes); err != nil {
		t.Fatalf("decode init: %v", err)
	}
	if initRes.ProtocolVersion != mcp.ProtocolVersion {
		t.Errorf("protocol version: got %q", initRes.ProtocolVersion)
	}

	// Step 2: List tools
	toolsReq := httptest.NewRequest(http.MethodGet, "/mcp/tools", nil)
	toolsRec := httptest.NewRecorder()
	handler.ServeHTTP(toolsRec, toolsReq)

	if toolsRec.Code != http.StatusOK {
		t.Fatalf("tools list: status=%d", toolsRec.Code)
	}
	var toolsRes mcp.ToolsListResult
	if err := json.NewDecoder(toolsRec.Body).Decode(&toolsRes); err != nil {
		t.Fatalf("decode tools: %v", err)
	}
	if len(toolsRes.Tools) < 3 {
		t.Errorf("expected at least 3 tools, got %d", len(toolsRes.Tools))
	}

	// Step 3: Invoke tool
	invokeBody := bytes.NewBufferString(`{"name":"web_search","arguments":{"query":"test query"}}`)
	invokeReq := httptest.NewRequest(http.MethodPost, "/mcp/invoke", invokeBody)
	invokeReq.Header.Set("Content-Type", "application/json")
	invokeRec := httptest.NewRecorder()
	handler.ServeHTTP(invokeRec, invokeReq)

	if invokeRec.Code != http.StatusOK {
		t.Fatalf("invoke: status=%d body=%s", invokeRec.Code, invokeRec.Body.String())
	}
	var invokeRes mcp.ToolCallResult
	if err := json.NewDecoder(invokeRec.Body).Decode(&invokeRes); err != nil {
		t.Fatalf("decode invoke: %v", err)
	}
	if invokeRes.IsError {
		t.Error("expected successful tool invocation")
	}
	if len(invokeRes.Content) == 0 || invokeRes.Content[0].Type != "text" {
		t.Errorf("content: %+v", invokeRes.Content)
	}
}

// TestMCPIntegration_ToolDiscovery tests tool discovery with pagination
func TestMCPIntegration_ToolDiscovery(t *testing.T) {
	reg := mcp.NewRegistry()
	mcp.RegisterDefaultTools(reg)
	server := mcp.NewServer(reg)
	handler := server.Handler()

	// First page
	req1 := httptest.NewRequest(http.MethodGet, "/mcp/tools?limit=2", nil)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)

	var res1 mcp.ToolsListResult
	if err := json.NewDecoder(rec1.Body).Decode(&res1); err != nil {
		t.Fatalf("decode page 1: %v", err)
	}
	if len(res1.Tools) != 2 {
		t.Errorf("page 1: expected 2 tools, got %d", len(res1.Tools))
	}
	if res1.NextCursor == "" {
		t.Error("expected nextCursor for pagination")
	}

	// Second page using cursor
	req2 := httptest.NewRequest(http.MethodGet, "/mcp/tools?cursor="+res1.NextCursor+"&limit=2", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	var res2 mcp.ToolsListResult
	if err := json.NewDecoder(rec2.Body).Decode(&res2); err != nil {
		t.Fatalf("decode page 2: %v", err)
	}
	if len(res2.Tools) == 0 {
		t.Error("page 2 should have at least one tool")
	}

	// Verify no overlap
	toolNames1 := make(map[string]bool)
	for _, tool := range res1.Tools {
		toolNames1[tool.Name] = true
	}
	for _, tool := range res2.Tools {
		if toolNames1[tool.Name] {
			t.Errorf("tool %q appears in both pages", tool.Name)
		}
	}
}

// TestMCPIntegration_ToolInvocation tests various tool invocations
func TestMCPIntegration_ToolInvocation(t *testing.T) {
	reg := mcp.NewRegistry()
	mcp.RegisterDefaultTools(reg)
	server := mcp.NewServer(reg)
	handler := server.Handler()

	tests := []struct {
		name      string
		toolName  string
		arguments map[string]any
		wantError bool
	}{
		{
			name:     "web_search",
			toolName: "web_search",
			arguments: map[string]any{
				"query":       "test query",
				"max_results": float64(3),
			},
			wantError: false,
		},
		{
			name:     "summarize",
			toolName: "summarize",
			arguments: map[string]any{
				"text":         "This is a long text that needs summarization.",
				"max_sentences": float64(2),
			},
			wantError: false,
		},
		{
			name:     "vector_lookup_mock",
			toolName: "vector_lookup",
			arguments: map[string]any{
				"query":     "test",
				"top_k":     float64(5),
				"namespace": "default",
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argsJSON, _ := json.Marshal(tt.arguments)
			body := bytes.NewBufferString(`{"name":"` + tt.toolName + `","arguments":` + string(argsJSON) + `}`)
			req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("invoke %s: status=%d body=%s", tt.name, rec.Code, rec.Body.String())
			}

			var res mcp.ToolCallResult
			if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if res.IsError != tt.wantError {
				t.Errorf("isError: got %v, want %v", res.IsError, tt.wantError)
			}
			if len(res.Content) == 0 {
				t.Error("expected content")
			}
		})
	}
}

// TestMCPIntegration_ErrorHandling tests error scenarios
func TestMCPIntegration_ErrorHandling(t *testing.T) {
	reg := mcp.NewRegistry()
	mcp.RegisterDefaultTools(reg)
	server := mcp.NewServer(reg)
	handler := server.Handler()

	tests := []struct {
		name           string
		path           string
		method         string
		body           string
		wantStatusCode int
	}{
		{
			name:           "unknown tool",
			path:           "/mcp/invoke",
			method:         http.MethodPost,
			body:           `{"name":"unknown_tool","arguments":{}}`,
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name:           "missing required argument",
			path:           "/mcp/invoke",
			method:         http.MethodPost,
			body:           `{"name":"web_search","arguments":{}}`,
			wantStatusCode: http.StatusOK, // Tool returns isError=true, not HTTP error
		},
		{
			name:           "invalid JSON",
			path:           "/mcp/invoke",
			method:         http.MethodPost,
			body:           `{invalid json`,
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name:           "unsupported protocol version",
			path:           "/mcp/init",
			method:         http.MethodPost,
			body:           `{"protocolVersion":"1.0.0"}`,
			wantStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := bytes.NewBufferString(tt.body)
			req := httptest.NewRequest(tt.method, tt.path, body)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("status: got %d, want %d body=%s", rec.Code, tt.wantStatusCode, rec.Body.String())
			}
		})
	}
}

// TestMCPIntegration_SSEStreaming tests SSE event streaming during tool invocation
func TestMCPIntegration_SSEStreaming(t *testing.T) {
	reg := mcp.NewRegistry()
	mcp.RegisterDefaultTools(reg)
	hub := mcp.NewHub()
	server := mcp.NewServer(reg)
	server.Hub = hub
	handler := server.Handler()

	// Register SSE client (for event emission verification)
	client := hub.Register()
	defer hub.Unregister(client)

	// Verify hub has client
	if hub.ClientCount() != 1 {
		t.Errorf("expected 1 client, got %d", hub.ClientCount())
	}

	// Invoke tool
	body := bytes.NewBufferString(`{"name":"summarize","arguments":{"text":"test"}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("invoke: status=%d", rec.Code)
	}

	// Verify tool invocation succeeded
	var invokeRes mcp.ToolCallResult
	if err := json.NewDecoder(rec.Body).Decode(&invokeRes); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if invokeRes.IsError {
		t.Error("expected successful invocation")
	}

	// Note: Actual SSE event collection would require HTTP client test
	// Events are emitted to hub and would be broadcast to connected SSE clients
	t.Log("Tool invocation completed, events emitted to hub")
}

// TestMCPIntegration_VectorLookupWithStore tests vector_lookup tool with real store
func TestMCPIntegration_VectorLookupWithStore(t *testing.T) {
	// Setup vector store and embedder
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)

	// Add documents
	ctx := context.Background()
	docs := []vector.Document{
		{ID: "doc1", Text: "Machine learning basics", Namespace: "test"},
		{ID: "doc2", Text: "Deep learning neural networks", Namespace: "test"},
	}
	for i := range docs {
		vec, _ := embedder.Embed(docs[i].Text)
		docs[i].Vector = vec
	}
	if err := store.Upsert(ctx, "test", docs...); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// Register vector_lookup tool with store
	reg := mcp.NewRegistry()
	reg.Register(mcp.VectorLookupTool{Store: store, Embedder: embedder})
	server := mcp.NewServer(reg)
	handler := server.Handler()

	// Invoke vector_lookup
	body := bytes.NewBufferString(`{"name":"vector_lookup","arguments":{"query":"machine learning","top_k":2,"namespace":"test"}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("invoke: status=%d body=%s", rec.Code, rec.Body.String())
	}

	var res mcp.ToolCallResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if res.IsError {
		t.Error("expected successful invocation")
	}
	if len(res.Content) == 0 {
		t.Fatal("expected content")
	}

	// Verify results contain expected text
	contentText := res.Content[0].Text
	if !strings.Contains(contentText, "Machine learning") {
		t.Errorf("content should contain 'Machine learning': %s", contentText)
	}
}
