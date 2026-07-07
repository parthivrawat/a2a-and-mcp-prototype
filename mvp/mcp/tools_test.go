package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"

	"mvp/vector"
)

func TestWebSearchTool_Metadata(t *testing.T) {
	var tool WebSearchTool
	meta := tool.Metadata()
	if meta.Name != "web_search" {
		t.Errorf("name: %q", meta.Name)
	}
	if meta.InputSchema.Type != "object" {
		t.Errorf("inputSchema.type: %q", meta.InputSchema.Type)
	}
	if _, ok := meta.InputSchema.Properties["query"]; !ok {
		t.Error("expected query in properties")
	}
}

func TestWebSearchTool_Invoke_missingQueryAndSuccess(t *testing.T) {
	var tool WebSearchTool
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !isErr || len(content) == 0 {
		t.Error("expected validation error for missing query")
	}
	content, isErr, err = tool.Invoke(ctx, map[string]any{"query": "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if isErr || len(content) == 0 {
		t.Error("expected success with query")
	}
	if content[0].Type != "text" || !strings.Contains(content[0].Text, "hello") {
		t.Errorf("content: %+v", content)
	}
}

func TestWebSearchTool_Invoke_maxResults(t *testing.T) {
	var tool WebSearchTool
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{"query": "q", "max_results": float64(3)})
	if err != nil {
		t.Fatal(err)
	}
	if isErr {
		t.Error("expected success")
	}
	if len(content) != 1 {
		t.Fatal("expected one content item")
	}
	if !strings.Contains(content[0].Text, "3 mock result") {
		t.Errorf("expected max_results=3 in output: %s", content[0].Text)
	}
}

func TestWebSearchTool_Invoke_maxResultsClamped(t *testing.T) {
	var tool WebSearchTool
	ctx := context.Background()
	content, _, _ := tool.Invoke(ctx, map[string]any{"query": "q", "max_results": float64(100)})
	if len(content) == 0 {
		t.Fatal("expected content")
	}
	if !strings.Contains(content[0].Text, "20 mock result") {
		t.Errorf("max_results should be clamped to 20: %s", content[0].Text)
	}
}

func TestSummarizeTool_Metadata(t *testing.T) {
	var tool SummarizeTool
	meta := tool.Metadata()
	if meta.Name != "summarize" {
		t.Errorf("name: %q", meta.Name)
	}
	if _, ok := meta.InputSchema.Properties["text"]; !ok {
		t.Error("expected text in properties")
	}
}

func TestSummarizeTool_Invoke_missingText(t *testing.T) {
	var tool SummarizeTool
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !isErr {
		t.Error("expected isError for missing text")
	}
	if len(content) == 0 || !strings.Contains(content[0].Text, "missing") {
		t.Errorf("content: %+v", content)
	}
}

func TestSummarizeTool_Invoke_longText(t *testing.T) {
	var tool SummarizeTool
	ctx := context.Background()
	long := strings.Repeat("word ", 50)
	content, isErr, err := tool.Invoke(ctx, map[string]any{"text": long, "max_sentences": float64(2)})
	if err != nil {
		t.Fatal(err)
	}
	if isErr {
		t.Error("expected success")
	}
	if len(content) != 1 || content[0].Type != "text" {
		t.Errorf("content: %+v", content)
	}
	if !strings.Contains(content[0].Text, "Mock summary") {
		t.Errorf("output: %s", content[0].Text)
	}
}

func TestVectorLookupTool_Metadata_schema(t *testing.T) {
	var tool VectorLookupTool
	meta := tool.Metadata()
	if meta.Name != "vector_lookup" {
		t.Errorf("name: %q", meta.Name)
	}
	if _, ok := meta.InputSchema.Properties["query"]; !ok {
		t.Error("expected query in properties")
	}
}

func TestVectorLookupTool_Invoke_mockNoStore(t *testing.T) {
	var tool VectorLookupTool
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{"query": "test", "namespace": "ns", "top_k": float64(3)})
	if err != nil {
		t.Fatal(err)
	}
	if isErr {
		t.Error("expected success for mock")
	}
	if len(content) != 1 {
		t.Fatal("expected one content")
	}
	if !strings.Contains(content[0].Text, "Mock vector lookup") || !strings.Contains(content[0].Text, "ns") {
		t.Errorf("content: %s", content[0].Text)
	}
}

func TestVectorLookupTool_Invoke_missingQuery(t *testing.T) {
	var tool VectorLookupTool
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !isErr {
		t.Error("expected isError for missing query")
	}
	if len(content) == 0 {
		t.Error("expected error content")
	}
}

// mockVectorStore and mockEmbedder for VectorLookupTool error paths.
type mockVectorStore struct {
	searchErr error
	results   []vector.SearchResult
}

func (m *mockVectorStore) Upsert(ctx context.Context, namespace string, docs ...vector.Document) error {
	return nil
}
func (m *mockVectorStore) Search(ctx context.Context, namespace string, queryVector []float32, topK int) ([]vector.SearchResult, error) {
	if m.searchErr != nil {
		return nil, m.searchErr
	}
	return m.results, nil
}
func (m *mockVectorStore) GetByID(ctx context.Context, namespace, id string) (*vector.Document, error) {
	return nil, nil
}
func (m *mockVectorStore) Delete(ctx context.Context, namespace string, ids ...string) error {
	return nil
}
func (m *mockVectorStore) Dimension() int { return 4 }

type mockEmbedder struct {
	embedErr error
	vec      []float32
}

func (m *mockEmbedder) Embed(text string) ([]float32, error) {
	if m.embedErr != nil {
		return nil, m.embedErr
	}
	if m.vec != nil {
		return m.vec, nil
	}
	return []float32{0, 0, 0, 0}, nil
}
func (m *mockEmbedder) Dimension() int { return 4 }

func TestVectorLookupTool_Invoke_embedError(t *testing.T) {
	tool := VectorLookupTool{
		Store:    &mockVectorStore{},
		Embedder: &mockEmbedder{embedErr: errors.New("embed failed")},
	}
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{"query": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !isErr {
		t.Error("expected isError when embedder fails")
	}
	if len(content) == 0 || !strings.Contains(content[0].Text, "embedding failed") {
		t.Errorf("content: %+v", content)
	}
}

func TestVectorLookupTool_Invoke_searchError(t *testing.T) {
	tool := VectorLookupTool{
		Store:    &mockVectorStore{searchErr: errors.New("search failed")},
		Embedder: &mockEmbedder{},
	}
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{"query": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !isErr {
		t.Error("expected isError when search fails")
	}
	if len(content) == 0 || !strings.Contains(content[0].Text, "search failed") {
		t.Errorf("content: %+v", content)
	}
}

func TestVectorLookupTool_Invoke_withResults(t *testing.T) {
	tool := VectorLookupTool{
		Store: &mockVectorStore{
			results: []vector.SearchResult{
				{Document: vector.Document{Text: "doc1"}, Score: 0.9},
				{Document: vector.Document{Text: "doc2"}, Score: 0.8},
			},
		},
		Embedder: &mockEmbedder{},
	}
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{"query": "x", "top_k": float64(5)})
	if err != nil {
		t.Fatal(err)
	}
	if isErr {
		t.Error("expected success")
	}
	text := content[0].Text
	if !strings.Contains(text, "doc1") || !strings.Contains(text, "doc2") || !strings.Contains(text, "0.900") {
		t.Errorf("content: %s", text)
	}
}

// MockTool for registry and server tests: returns predefined content or error.
type MockTool struct {
	NameStr        string
	InvokeErr      error
	InvokeContent  []ContentItem
	InvokeIsError  bool
}

func (m MockTool) Metadata() ToolDef {
	return ToolDef{
		Name:        m.NameStr,
		Description: "mock tool",
		InputSchema: InputSchema{Type: "object"},
	}
}

func (m MockTool) Invoke(ctx context.Context, arguments map[string]any) ([]ContentItem, bool, error) {
	if m.InvokeErr != nil {
		return nil, false, m.InvokeErr
	}
	if m.InvokeContent == nil {
		return []ContentItem{{Type: "text", Text: "ok"}}, false, nil
	}
	return m.InvokeContent, m.InvokeIsError, nil
}

func TestMockTool_Invoke(t *testing.T) {
	tool := MockTool{NameStr: "mock"}
	meta := tool.Metadata()
	if meta.Name != "mock" {
		t.Errorf("name: %q", meta.Name)
	}
	content, isErr, err := tool.Invoke(context.Background(), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if isErr || len(content) != 1 || content[0].Text != "ok" {
		t.Errorf("content=%+v isErr=%v", content, isErr)
	}
}

func TestMockTool_Invoke_returnsError(t *testing.T) {
	tool := MockTool{NameStr: "fail", InvokeErr: errors.New("tool failed")}
	_, _, err := tool.Invoke(context.Background(), map[string]any{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRegistry_Register_nilTool(t *testing.T) {
	reg := NewRegistry()
	reg.Register(nil)
	if len(reg.List()) != 0 {
		t.Error("Register(nil) should not add tool")
	}
}

func TestRegistry_Register_emptyName(t *testing.T) {
	reg := NewRegistry()
	reg.Register(MockTool{NameStr: ""})
	if len(reg.List()) != 0 {
		t.Error("Register tool with empty name should not add")
	}
}
