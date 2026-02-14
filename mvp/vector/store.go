// Package vector provides vector store interface and in-memory implementation.
package vector

import "context"

// Document is a single item stored in the vector store.
type Document struct {
	ID        string
	Vector    []float32
	Text      string
	Metadata  map[string]string
	Namespace string
}

// SearchResult is a document with similarity score (higher = more similar).
type SearchResult struct {
	Document Document
	Score    float32
}

// Store is the interface for vector storage and similarity search.
type Store interface {
	// Upsert inserts or updates documents in the given namespace.
	Upsert(ctx context.Context, namespace string, docs ...Document) error
	// Search returns the top-k most similar documents to the query vector in the namespace.
	Search(ctx context.Context, namespace string, queryVector []float32, topK int) ([]SearchResult, error)
	// GetByID returns a document by ID and namespace, or nil if not found.
	GetByID(ctx context.Context, namespace, id string) (*Document, error)
	// Delete removes documents by IDs from the namespace.
	Delete(ctx context.Context, namespace string, ids ...string) error
	// Dimension returns the expected vector dimension for this store.
	Dimension() int
}
