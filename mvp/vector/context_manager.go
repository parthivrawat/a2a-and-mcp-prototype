package vector

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// ContextCache is the interface for caching retrieved context (e.g. by query key).
// TTL is in seconds. Use cache.MemoryCache with cache.NewContextCacheAdapter to plug in.
type ContextCache interface {
	Get(key string) (value string, ok bool)
	SetWithTTL(key, value string, ttlSeconds int)
}

// ContextManager enriches queries with relevant stored context using the vector store and embedder.
type ContextManager struct {
	store             Store
	embedder          Embedder
	maxContextChars   int
	defaultNamespace  string
	cache             ContextCache
	cacheTTLSeconds  int
}

// ContextManagerConfig configures the context manager.
type ContextManagerConfig struct {
	Store            Store
	Embedder         Embedder
	MaxContextLength int    // max total characters of retrieved context to inject
	DefaultNamespace string
	Cache            ContextCache // optional; when set, RetrieveContext/EnrichForLLM use it
	CacheTTLSeconds  int          // TTL for cache entries when Cache is set (default 300)
}

// NewContextManager creates a context manager with the given config.
func NewContextManager(cfg ContextManagerConfig) *ContextManager {
	if cfg.MaxContextLength <= 0 {
		cfg.MaxContextLength = 4000
	}
	if cfg.DefaultNamespace == "" {
		cfg.DefaultNamespace = "default"
	}
	if cfg.CacheTTLSeconds <= 0 {
		cfg.CacheTTLSeconds = 300
	}
	return &ContextManager{
		store:            cfg.Store,
		embedder:         cfg.Embedder,
		maxContextChars:  cfg.MaxContextLength,
		defaultNamespace: cfg.DefaultNamespace,
		cache:            cfg.Cache,
		cacheTTLSeconds:  cfg.CacheTTLSeconds,
	}
}

// AddDocuments embeds and stores documents in the default namespace for later retrieval.
func (m *ContextManager) AddDocuments(ctx context.Context, namespace string, texts []string) error {
	if namespace == "" {
		namespace = m.defaultNamespace
	}
	docs := make([]Document, 0, len(texts))
	for i, text := range texts {
		if text == "" {
			continue
		}
		vec, err := m.embedder.Embed(text)
		if err != nil {
			return err
		}
		id := fmt.Sprintf("doc-%d-%s", i, uuid.New().String()[:8])
		docs = append(docs, Document{
			ID:        id,
			Vector:    vec,
			Text:      text,
			Namespace: namespace,
		})
	}
	return m.store.Upsert(ctx, namespace, docs...)
}

// RetrieveContext returns relevant context text for the query (embed query, search, concatenate).
// Uses cache when configured to improve response times for repeated queries.
func (m *ContextManager) RetrieveContext(ctx context.Context, query string, topK int, namespace string) (string, error) {
	if namespace == "" {
		namespace = m.defaultNamespace
	}
	if topK <= 0 {
		topK = 5
	}
	cacheKey := ""
	if m.cache != nil {
		cacheKey = fmt.Sprintf("ctx:%s:%s:%d", namespace, query, topK)
		if cached, ok := m.cache.Get(cacheKey); ok {
			return cached, nil
		}
	}
	queryVec, err := m.embedder.Embed(query)
	if err != nil {
		return "", err
	}
	results, err := m.store.Search(ctx, namespace, queryVec, topK)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	remaining := m.maxContextChars
	for _, r := range results {
		if remaining <= 0 {
			break
		}
		text := r.Document.Text
		if len(text) > remaining {
			text = text[:remaining]
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(text)
		remaining -= len(text) + 2
	}
	out := b.String()
	if m.cache != nil && cacheKey != "" {
		m.cache.SetWithTTL(cacheKey, out, m.cacheTTLSeconds)
	}
	return out, nil
}

// EnrichForLLM returns a prompt string with retrieved context prepended for use in LLM calls.
// If no context is found, returns the original query.
func (m *ContextManager) EnrichForLLM(ctx context.Context, query string, topK int, namespace string) (enrichedPrompt string, err error) {
	ctxText, err := m.RetrieveContext(ctx, query, topK, namespace)
	if err != nil {
		return "", err
	}
	if ctxText == "" {
		return query, nil
	}
	return "Relevant context:\n" + ctxText + "\n\nUser query: " + query, nil
}
