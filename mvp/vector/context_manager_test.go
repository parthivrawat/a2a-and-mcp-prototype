package vector

import (
	"context"
	"strings"
	"testing"
)

func TestContextManager_AddAndRetrieve(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore(8)
	embedder := NewMockEmbedder(8)
	mgr := NewContextManager(ContextManagerConfig{
		Store:            store,
		Embedder:         embedder,
		MaxContextLength: 1000,
	})

	err := mgr.AddDocuments(ctx, "ns1", []string{"Go is a programming language.", "Rust is systems programming."})
	if err != nil {
		t.Fatal(err)
	}

	ctxText, err := mgr.RetrieveContext(ctx, "programming language", 2, "ns1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ctxText, "Go is") {
		t.Errorf("expected context to contain Go sentence, got %q", ctxText)
	}
}

func TestContextManager_EnrichForLLM(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore(8)
	embedder := NewMockEmbedder(8)
	mgr := NewContextManager(ContextManagerConfig{
		Store:            store,
		Embedder:         embedder,
		MaxContextLength: 500,
	})

	_ = mgr.AddDocuments(ctx, "", []string{"The answer is 42."})
	enriched, err := mgr.EnrichForLLM(ctx, "What is the answer?", 3, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(enriched, "Relevant context:") {
		t.Errorf("expected enriched prompt to contain context header, got %q", enriched)
	}
	if !strings.Contains(enriched, "User query: What is the answer?") {
		t.Errorf("expected user query in enriched prompt, got %q", enriched)
	}
}
