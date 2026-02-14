package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer_Init(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	srv := NewServer(reg)
	handler := srv.Handler()

	body := bytes.NewBufferString(`{"protocolVersion":"2024-11-05","clientInfo":{"name":"test","version":"1.0"}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/init", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("init: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var res InitResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("init response decode: %v", err)
	}
	if res.ProtocolVersion != ProtocolVersion {
		t.Errorf("protocolVersion: got %q want %q", res.ProtocolVersion, ProtocolVersion)
	}
	if res.Capabilities.Tools == nil || !res.Capabilities.Tools.ListChanged {
		t.Error("expected tools capability with listChanged")
	}
	if res.ServerInfo.Name == "" {
		t.Error("expected serverInfo.name")
	}
}

func TestServer_Init_UnsupportedVersion(t *testing.T) {
	reg := NewRegistry()
	srv := NewServer(reg)
	handler := srv.Handler()

	body := bytes.NewBufferString(`{"protocolVersion":"1.0.0"}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/init", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("init unsupported version: status=%d", rec.Code)
	}
}

func TestServer_Tools(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	srv := NewServer(reg)
	handler := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/mcp/tools", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("tools: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var res ToolsListResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("tools response decode: %v", err)
	}
	if len(res.Tools) < 3 {
		t.Errorf("expected at least 3 tools, got %d", len(res.Tools))
	}
	names := make(map[string]bool)
	for _, td := range res.Tools {
		names[td.Name] = true
	}
	for _, name := range []string{"web_search", "vector_lookup", "summarize"} {
		if !names[name] {
			t.Errorf("missing tool %q", name)
		}
	}
}

func TestServer_Invoke(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	srv := NewServer(reg)
	handler := srv.Handler()

	body := bytes.NewBufferString(`{"name":"web_search","arguments":{"query":"test query"}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("invoke: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var res ToolCallResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("invoke response decode: %v", err)
	}
	if res.IsError {
		t.Error("expected isError false for successful call")
	}
	if len(res.Content) == 0 || res.Content[0].Type != "text" {
		t.Errorf("expected text content, got %+v", res.Content)
	}
}

func TestServer_Invoke_UnknownTool(t *testing.T) {
	reg := NewRegistry()
	srv := NewServer(reg)
	handler := srv.Handler()

	body := bytes.NewBufferString(`{"name":"unknown_tool","arguments":{}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("invoke unknown tool: status=%d", rec.Code)
	}
}

func TestServer_Init_WrongMethod(t *testing.T) {
	srv := NewServer(NewRegistry())
	handler := srv.Handler()
	req := httptest.NewRequest(http.MethodGet, "/mcp/init", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("init GET: status=%d", rec.Code)
	}
}

func TestServer_Init_ParseError(t *testing.T) {
	srv := NewServer(NewRegistry())
	handler := srv.Handler()
	body := bytes.NewBufferString(`{invalid json`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/init", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("init parse error: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestServer_Tools_WrongMethod(t *testing.T) {
	srv := NewServer(NewRegistry())
	handler := srv.Handler()
	req := httptest.NewRequest(http.MethodPost, "/mcp/tools", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("tools POST: status=%d", rec.Code)
	}
}

func TestServer_Invoke_WrongMethod(t *testing.T) {
	srv := NewServer(NewRegistry())
	handler := srv.Handler()
	req := httptest.NewRequest(http.MethodGet, "/mcp/invoke", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("invoke GET: status=%d", rec.Code)
	}
}

func TestServer_Invoke_EmptyName(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	srv := NewServer(reg)
	handler := srv.Handler()
	body := bytes.NewBufferString(`{"name":"","arguments":{}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invoke empty name: status=%d", rec.Code)
	}
}

func TestServer_Invoke_ParseError(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	srv := NewServer(reg)
	handler := srv.Handler()
	body := bytes.NewBufferString(`{not json`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invoke parse error: status=%d", rec.Code)
	}
}

func TestServer_Invoke_NilArguments(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	srv := NewServer(reg)
	handler := srv.Handler()
	body := bytes.NewBufferString(`{"name":"summarize"}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("invoke with omitted arguments: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var res ToolCallResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Error("expected isError true when required argument missing")
	}
}

func TestServer_Tools_EmptyRegistry(t *testing.T) {
	reg := NewRegistry()
	srv := NewServer(reg)
	handler := srv.Handler()
	req := httptest.NewRequest(http.MethodGet, "/mcp/tools", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("tools empty: status=%d", rec.Code)
	}
	var res ToolsListResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 0 {
		t.Errorf("expected 0 tools, got %d", len(res.Tools))
	}
}

// errTool is a tool that returns an error from Invoke (for error handling tests).
type errTool struct{ err error }

func (e errTool) Metadata() ToolDef {
	return ToolDef{Name: "err_tool", Description: "fails", InputSchema: InputSchema{Type: "object"}}
}

func (e errTool) Invoke(ctx context.Context, arguments map[string]any) ([]ContentItem, bool, error) {
	return nil, false, e.err
}

func TestServer_Invoke_ToolReturnsError(t *testing.T) {
	reg := NewRegistry()
	reg.Register(errTool{err: errors.New("tool execution failed")})
	srv := NewServer(reg)
	handler := srv.Handler()
	body := bytes.NewBufferString(`{"name":"err_tool","arguments":{}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp/invoke", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("invoke tool error: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestWebSearchTool_Invoke_Validation(t *testing.T) {
	var tool WebSearchTool
	ctx := context.Background()
	// Missing required "query"
	content, isErr, err := tool.Invoke(ctx, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !isErr || len(content) == 0 {
		t.Error("expected validation error for missing query")
	}
	// With query
	content, isErr, err = tool.Invoke(ctx, map[string]any{"query": "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if isErr || len(content) == 0 {
		t.Error("expected success with query")
	}
}
