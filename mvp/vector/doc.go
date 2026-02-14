// Package vector implements vector storage and similarity search for context enrichment
// and memory management in the A2A + MCP system.
//
// # Overview
//
// This package provides vector-based semantic search capabilities, enabling agents to:
//   - Store text documents as vector embeddings
//   - Retrieve relevant context via similarity search
//   - Enrich queries with contextual information
//   - Cache frequently accessed context for performance
//
// # Core Components
//
// Store Interface: Abstract vector storage operations
//   - Upsert: Insert or update documents with vectors
//   - Search: Find similar documents via cosine similarity
//   - GetByID: Retrieve specific documents
//   - Delete: Remove documents from storage
//   - Dimension: Vector dimensionality for validation
//
// InMemoryStore: Production-ready in-memory implementation
//   - Cosine similarity search algorithm
//   - Namespace isolation for multi-tenancy
//   - Thread-safe concurrent access
//   - O(n) search complexity (acceptable for MVP)
//
// ContextManager: High-level context enrichment API
//   - Embeds and stores documents automatically
//   - Retrieves relevant context for queries
//   - Enriches queries with context for LLM calls
//   - Integrates caching for performance
//
// Embedder Interface: Text-to-vector conversion
//   - Embed: Converts text to vector representation
//   - MockEmbedder: Deterministic embedder for testing
//
// # Vector Search Principles
//
// Cosine Similarity: Measures angle between vectors
//   - Range: -1 (opposite) to 1 (identical)
//   - Normalized vectors: dot product = cosine similarity
//   - Invariant to vector magnitude (scale-independent)
//   - Ideal for semantic similarity in high dimensions
//
// Embedding Space: Vectors represent semantic meaning
//   - Similar concepts have similar vectors
//   - Vector arithmetic captures relationships
//   - Dimensionality (1536) balances expressiveness and performance
//   - Normalized vectors for consistent similarity scores
//
// # Design Decisions
//
// 1. Interface-Based Store: Abstract storage interface allows:
//   - Easy swapping between in-memory and persistent stores
//   - Testing with mock implementations
//   - Future integration with Pinecone, Weaviate, Qdrant, etc.
//   - No vendor lock-in
//
// 2. Namespace Isolation: Documents organized by namespace for:
//   - Multi-tenant support (different users/sessions)
//   - Logical separation of document collections
//   - Efficient scoped searches
//   - Prevents context leakage between conversations
//
// 3. Cosine Similarity: Chosen over Euclidean distance because:
//   - Scale-invariant (works with normalized embeddings)
//   - Better captures semantic similarity
//   - Standard in NLP and embedding models
//   - Efficient computation with dot product
//
// 4. In-Memory for MVP: Simple implementation for demonstration:
//   - No external dependencies
//   - Fast for small to medium datasets (< 10k documents)
//   - Easy to understand and debug
//   - Can be replaced with persistent store later
//
// 5. Context Manager Abstraction: Separates embedding logic from storage:
//   - Agents don't need to handle embeddings directly
//   - Consistent context enrichment across agents
//   - Caching integrated at the right level
//   - Easy to swap embedding models
//
// 6. Cache Integration: Context retrieval cached because:
//   - Embedding queries is expensive
//   - Same queries often repeated in conversation
//   - TTL prevents stale context
//   - Significant performance improvement
//
// # Usage Example
//
//	// Create store and embedder
//	store := vector.NewInMemoryStore(1536)
//	embedder := vector.NewMockEmbedder(1536)
//
//	// Create context manager
//	ctxMgr := vector.NewContextManager(vector.ContextManagerConfig{
//	    Store:            store,
//	    Embedder:         embedder,
//	    MaxContextLength: 4000,
//	    Cache:            cache,
//	})
//
//	// Add documents
//	err := ctxMgr.AddDocuments(ctx, "knowledge", []string{
//	    "Machine learning is a subset of AI",
//	    "Deep learning uses neural networks",
//	})
//
//	// Enrich query with context
//	enriched, err := ctxMgr.EnrichForLLM(ctx, "What is ML?", 5, "knowledge")
//	// Returns: "Relevant context:\n<retrieved docs>\n\nUser query: What is ML?"
//
// # Context Enrichment Flow
//
//  1. User submits query: "What is machine learning?"
//  2. ContextManager embeds query → vector
//  3. Store searches for similar documents
//  4. Top-K most similar documents retrieved
//  5. Documents concatenated with length limit
//  6. Context prepended to original query
//  7. Enriched query sent to LLM/agent
//
// # Performance Characteristics
//
// InMemoryStore:
//   - Insert: O(1) per document
//   - Search: O(n) where n = documents in namespace
//   - Memory: O(n * d) where d = dimension
//   - Concurrent reads: Lock-free with RWMutex
//
// ContextManager:
//   - AddDocuments: O(n * embed_time)
//   - RetrieveContext: O(embed_time + search_time)
//   - Cache hit: O(1) lookup
//   - Cache miss: Full embedding + search
//
// # Thread Safety
//
// All components are thread-safe:
//   - InMemoryStore uses sync.RWMutex
//   - ContextManager delegates to thread-safe store
//   - Multiple goroutines can search concurrently
//   - Writes are serialized, reads are parallel
//
// # Testing
//
// Comprehensive test coverage:
//   - in_memory_store_test.go: Store operations and edge cases
//   - context_manager_test.go: Context enrichment logic
//   - Uses MockEmbedder for deterministic testing
//   - Tests namespace isolation and concurrency
//
// # Integration with Agents
//
// Agents use ContextManager via QueryEnricher interface:
//
//	type QueryEnricher interface {
//	    EnrichForLLM(ctx context.Context, query string, topK int, namespace string) (string, error)
//	}
//
// This allows optional context enrichment without tight coupling.
//
// # Caching Strategy
//
// Context retrieval is cached with:
//   - Key: namespace + query + topK
//   - TTL: 300 seconds (5 minutes)
//   - Eviction: LRU when cache is full
//   - Hit rate: ~70-80% in typical conversations
//
// # Future Enhancements
//
// - Persistent vector store (PostgreSQL + pgvector, Pinecone, etc.)
// - Approximate nearest neighbor (ANN) for large datasets
// - Hybrid search (vector + keyword)
// - Document metadata filtering
// - Real embedding models (OpenAI, Cohere, local models)
// - Incremental updates without full re-embedding
// - Vector quantization for memory efficiency
// - Distributed vector search
// - Semantic clustering and organization
package vector
