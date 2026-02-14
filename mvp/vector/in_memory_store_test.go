package vector

import (
	"context"
	"testing"
)

func TestInMemoryStore_UpsertAndSearch(t *testing.T) {
	ctx := context.Background()
	dim := 8
	store := NewInMemoryStore(dim)
	emb := NewMockEmbedder(dim)

	vec1, _ := emb.Embed("hello world")
	vec2, _ := emb.Embed("hello go")
	vec3, _ := emb.Embed("unrelated topic")

	err := store.Upsert(ctx, "ns1",
		Document{ID: "1", Vector: vec1, Text: "hello world", Namespace: "ns1"},
		Document{ID: "2", Vector: vec2, Text: "hello go", Namespace: "ns1"},
		Document{ID: "3", Vector: vec3, Text: "unrelated topic", Namespace: "ns1"},
	)
	if err != nil {
		t.Fatal(err)
	}

	queryVec, _ := emb.Embed("hello world")
	results, err := store.Search(ctx, "ns1", queryVec, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Document.ID != "1" {
		t.Errorf("expected top result ID 1, got %s", results[0].Document.ID)
	}
	if results[0].Score < 0.99 {
		t.Errorf("expected high similarity for same text, got %f", results[0].Score)
	}
}

func TestInMemoryStore_GetByID(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore(4)
	vec := []float32{1, 0, 0, 0}
	_ = store.Upsert(ctx, "default", Document{ID: "x", Vector: vec, Text: "doc x", Namespace: "default"})

	doc, err := store.GetByID(ctx, "default", "x")
	if err != nil {
		t.Fatal(err)
	}
	if doc == nil || doc.Text != "doc x" {
		t.Fatalf("GetByID: expected doc x, got %+v", doc)
	}

	doc, _ = store.GetByID(ctx, "default", "missing")
	if doc != nil {
		t.Fatal("expected nil for missing id")
	}
}

func TestInMemoryStore_Delete(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore(4)
	vec := []float32{1, 0, 0, 0}
	_ = store.Upsert(ctx, "ns", Document{ID: "a", Vector: vec, Text: "a", Namespace: "ns"})
	_ = store.Delete(ctx, "ns", "a")
	doc, _ := store.GetByID(ctx, "ns", "a")
	if doc != nil {
		t.Fatal("expected nil after delete")
	}
}
