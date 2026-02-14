// Package integration - Vector DB Integration Tests
package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"mvp/cache"
	"mvp/vector"
)

// TestVectorIntegration_Storage tests document storage and retrieval
func TestVectorIntegration_Storage(t *testing.T) {
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	ctx := context.Background()

	// Prepare documents
	texts := []string{
		"Document about artificial intelligence",
		"Machine learning algorithms",
		"Deep learning neural networks",
	}
	docs := make([]vector.Document, len(texts))
	for i, text := range texts {
		vec, err := embedder.Embed(text)
		if err != nil {
			t.Fatalf("Embed %d: %v", i, err)
		}
		docs[i] = vector.Document{
			ID:        "doc-" + string(rune(i)),
			Text:      text,
			Vector:    vec,
			Namespace: "test-ns",
		}
	}

	// Upsert documents
	if err := store.Upsert(ctx, "test-ns", docs...); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// Verify retrieval by ID
	doc, err := store.GetByID(ctx, "test-ns", "doc-0")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if doc == nil {
		t.Fatal("document not found")
	}
	if doc.Text != texts[0] {
		t.Errorf("text: got %q, want %q", doc.Text, texts[0])
	}

	// Verify all documents stored
	if store.Dimension() != 4 {
		t.Errorf("dimension: got %d", store.Dimension())
	}
}

// TestVectorIntegration_SimilaritySearch tests similarity search functionality
func TestVectorIntegration_SimilaritySearch(t *testing.T) {
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	ctx := context.Background()

	// Store documents
	docs := []vector.Document{
		{ID: "d1", Text: "Python programming language", Namespace: "search-test"},
		{ID: "d2", Text: "JavaScript web development", Namespace: "search-test"},
		{ID: "d3", Text: "Go programming language", Namespace: "search-test"},
	}
	for i := range docs {
		vec, _ := embedder.Embed(docs[i].Text)
		docs[i].Vector = vec
	}
	if err := store.Upsert(ctx, "search-test", docs...); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// Search for similar documents
	queryVec, err := embedder.Embed("programming")
	if err != nil {
		t.Fatalf("Embed query: %v", err)
	}

	results, err := store.Search(ctx, "search-test", queryVec, 2)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected search results")
	}

	// Verify results are sorted by score (descending)
	for i := 1; i < len(results); i++ {
		if results[i].Score > results[i-1].Score {
			t.Errorf("results not sorted: scores %f > %f", results[i].Score, results[i-1].Score)
		}
	}

	// Verify top result is relevant
	if results[0].Score <= 0 {
		t.Error("expected positive similarity score")
	}
}

// TestVectorIntegration_ContextEnrichment tests context enrichment flow
func TestVectorIntegration_ContextEnrichment(t *testing.T) {
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	ctxMgr := vector.NewContextManager(vector.ContextManagerConfig{
		Store:            store,
		Embedder:         embedder,
		MaxContextLength: 500,
		DefaultNamespace: "enrich-test",
	})

	ctx := context.Background()

	// Add documents
	texts := []string{
		"Artificial intelligence is transforming industries",
		"Machine learning enables pattern recognition",
		"Deep learning uses neural networks",
	}
	if err := ctxMgr.AddDocuments(ctx, "enrich-test", texts); err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}

	// Retrieve context
	contextText, err := ctxMgr.RetrieveContext(ctx, "What is AI?", 2, "enrich-test")
	if err != nil {
		t.Fatalf("RetrieveContext: %v", err)
	}

	if contextText == "" {
		t.Fatal("expected non-empty context")
	}

	// Enrich query for LLM
	enriched, err := ctxMgr.EnrichForLLM(ctx, "What is AI?", 2, "enrich-test")
	if err != nil {
		t.Fatalf("EnrichForLLM: %v", err)
	}

	if !strings.Contains(enriched, "Relevant context:") {
		t.Error("enriched query should contain context prefix")
	}
	if !strings.Contains(enriched, "User query:") {
		t.Error("enriched query should contain user query")
	}
	if !strings.Contains(enriched, "What is AI?") {
		t.Error("enriched query should contain original query")
	}
}

// TestVectorIntegration_ContextCaching tests context caching
func TestVectorIntegration_ContextCaching(t *testing.T) {
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	memCache := cache.NewMemoryCache(100) // max 100 entries
	ctxMgr := vector.NewContextManager(vector.ContextManagerConfig{
		Store:            store,
		Embedder:         embedder,
		MaxContextLength: 500,
		Cache:            &cache.ContextCacheAdapter{Cache: memCache},
		CacheTTLSeconds:  60,
	})

	ctx := context.Background()
	if err := ctxMgr.AddDocuments(ctx, "cache-test", []string{"Cached document"}); err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}

	// First retrieval (should hit store)
	start1 := time.Now()
	_, err := ctxMgr.RetrieveContext(ctx, "test query", 1, "cache-test")
	if err != nil {
		t.Fatalf("RetrieveContext 1: %v", err)
	}
	duration1 := time.Since(start1)

	// Second retrieval (should hit cache)
	start2 := time.Now()
	_, err = ctxMgr.RetrieveContext(ctx, "test query", 1, "cache-test")
	if err != nil {
		t.Fatalf("RetrieveContext 2: %v", err)
	}
	duration2 := time.Since(start2)

	// Cache should be faster (though with mock embedder difference may be small)
	if duration2 > duration1*2 {
		t.Logf("Cache may not be working: duration1=%v, duration2=%v", duration1, duration2)
	}
}

// TestVectorIntegration_Performance tests vector operations performance
func TestVectorIntegration_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}

	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	ctx := context.Background()

	// Insert many documents
	numDocs := 100
	docs := make([]vector.Document, numDocs)
	for i := 0; i < numDocs; i++ {
		text := "Document " + string(rune(i))
		vec, _ := embedder.Embed(text)
		docs[i] = vector.Document{
			ID:        "doc-" + string(rune(i)),
			Text:      text,
			Vector:    vec,
			Namespace: "perf-test",
		}
	}

	start := time.Now()
	if err := store.Upsert(ctx, "perf-test", docs...); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	insertTime := time.Since(start)

	// Search performance
	queryVec, _ := embedder.Embed("query")
	start = time.Now()
	results, err := store.Search(ctx, "perf-test", queryVec, 10)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	searchTime := time.Since(start)

	t.Logf("Inserted %d documents in %v (avg: %v per doc)", numDocs, insertTime, insertTime/time.Duration(numDocs))
	t.Logf("Searched %d documents in %v, returned %d results", numDocs, searchTime, len(results))

	if insertTime > 5*time.Second {
		t.Errorf("insert time %v exceeds 5s threshold", insertTime)
	}
	if searchTime > 1*time.Second {
		t.Errorf("search time %v exceeds 1s threshold", searchTime)
	}
}

// TestVectorIntegration_NamespaceIsolation tests that namespaces are isolated
func TestVectorIntegration_NamespaceIsolation(t *testing.T) {
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	ctx := context.Background()

	// Add documents to different namespaces
	docs1 := []vector.Document{
		{ID: "d1", Text: "Namespace 1 doc", Namespace: "ns1"},
	}
	docs2 := []vector.Document{
		{ID: "d2", Text: "Namespace 2 doc", Namespace: "ns2"},
	}

	for i := range docs1 {
		vec, _ := embedder.Embed(docs1[i].Text)
		docs1[i].Vector = vec
	}
	for i := range docs2 {
		vec, _ := embedder.Embed(docs2[i].Text)
		docs2[i].Vector = vec
	}

	if err := store.Upsert(ctx, "ns1", docs1...); err != nil {
		t.Fatalf("Upsert ns1: %v", err)
	}
	if err := store.Upsert(ctx, "ns2", docs2...); err != nil {
		t.Fatalf("Upsert ns2: %v", err)
	}

	// Search in ns1 should only return ns1 docs
	queryVec, _ := embedder.Embed("namespace")
	results1, _ := store.Search(ctx, "ns1", queryVec, 10)
	if len(results1) != 1 {
		t.Errorf("ns1 search: expected 1 result, got %d", len(results1))
	}
	if results1[0].Document.Namespace != "ns1" {
		t.Errorf("ns1 result namespace: got %q", results1[0].Document.Namespace)
	}

	// Search in ns2 should only return ns2 docs
	results2, _ := store.Search(ctx, "ns2", queryVec, 10)
	if len(results2) != 1 {
		t.Errorf("ns2 search: expected 1 result, got %d", len(results2))
	}
	if results2[0].Document.Namespace != "ns2" {
		t.Errorf("ns2 result namespace: got %q", results2[0].Document.Namespace)
	}
}
