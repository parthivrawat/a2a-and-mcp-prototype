package vector

import (
	"context"
	"math"
	"sync"
)

// InMemoryStore is an in-memory vector store with cosine similarity search.
type InMemoryStore struct {
	mu         sync.RWMutex
	dim        int
	namespaces map[string]map[string]Document // namespace -> id -> doc
}

// NewInMemoryStore creates an in-memory store with the given vector dimension.
func NewInMemoryStore(dimension int) *InMemoryStore {
	if dimension <= 0 {
		dimension = 1536
	}
	return &InMemoryStore{
		dim:        dimension,
		namespaces: make(map[string]map[string]Document),
	}
}

// Dimension returns the expected vector dimension.
func (s *InMemoryStore) Dimension() int { return s.dim }

// Upsert inserts or updates documents.
func (s *InMemoryStore) Upsert(ctx context.Context, namespace string, docs ...Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.namespaces[namespace] == nil {
		s.namespaces[namespace] = make(map[string]Document)
	}
	ns := s.namespaces[namespace]
	for _, d := range docs {
		if len(d.Vector) != s.dim {
			continue
		}
		d.Namespace = namespace
		ns[d.ID] = d
	}
	return nil
}

// Search returns top-k documents by cosine similarity.
func (s *InMemoryStore) Search(ctx context.Context, namespace string, queryVector []float32, topK int) ([]SearchResult, error) {
	if len(queryVector) != s.dim || topK <= 0 {
		return nil, nil
	}
	s.mu.RLock()
	ns := s.namespaces[namespace]
	if ns == nil {
		s.mu.RUnlock()
		return nil, nil
	}
	docs := make([]Document, 0, len(ns))
	for _, d := range ns {
		docs = append(docs, d)
	}
	s.mu.RUnlock()

	qNorm := norm(queryVector)
	if qNorm == 0 {
		return nil, nil
	}

	type scored struct {
		doc   Document
		score float32
	}
	results := make([]scored, 0, len(docs))
	for _, d := range docs {
		if len(d.Vector) != s.dim {
			continue
		}
		score := cosineSimilarity(queryVector, d.Vector, qNorm, norm(d.Vector))
		results = append(results, scored{doc: d, score: score})
	}

	// sort by score descending (simple insertion sort for small k)
	for i := 1; i < len(results); i++ {
		for j := i; j > 0 && results[j].score > results[j-1].score; j-- {
			results[j], results[j-1] = results[j-1], results[j]
		}
	}
	if topK > len(results) {
		topK = len(results)
	}
	out := make([]SearchResult, topK)
	for i := 0; i < topK; i++ {
		out[i] = SearchResult{Document: results[i].doc, Score: results[i].score}
	}
	return out, nil
}

// GetByID returns a document by ID and namespace.
func (s *InMemoryStore) GetByID(ctx context.Context, namespace, id string) (*Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ns := s.namespaces[namespace]
	if ns == nil {
		return nil, nil
	}
	d, ok := ns[id]
	if !ok {
		return nil, nil
	}
	cp := d
	return &cp, nil
}

// Delete removes documents by IDs.
func (s *InMemoryStore) Delete(ctx context.Context, namespace string, ids ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ns := s.namespaces[namespace]
	if ns == nil {
		return nil
	}
	for _, id := range ids {
		delete(ns, id)
	}
	return nil
}

func norm(v []float32) float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	return float32(math.Sqrt(sum))
}

func cosineSimilarity(a, b []float32, aNorm, bNorm float32) float32 {
	if aNorm == 0 || bNorm == 0 {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return float32(dot) / (aNorm * bNorm)
}
