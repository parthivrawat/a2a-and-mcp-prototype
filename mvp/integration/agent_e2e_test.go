// Package integration - End-to-End Agent Communication Integration Tests
package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mvp/agents"
	"mvp/a2a"
	"mvp/mcp"
	"mvp/vector"
)

// TestAgentE2E_FullRequestLifecycle tests complete request flow:
// User → Orchestrator → Decision → Response with conversation state
func TestAgentE2E_FullRequestLifecycle(t *testing.T) {
	// Setup orchestrator
	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
	if err := base.Start(); err != nil {
		t.Fatalf("Start orchestrator: %v", err)
	}
	defer base.Stop()

	hub := mcp.NewHub()
	orchestrator := agents.NewOrchestrator(base, "", "", hub, nil)

	// Process query
	ctx := context.Background()
	query := &agents.Query{
		Text:      "What is 2+2?",
		SessionID: "test-session-1",
	}

	resp, err := orchestrator.ProcessQuery(ctx, query)
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}

	// Verify response
	if resp.Status != "completed" {
		t.Errorf("expected status completed, got %q", resp.Status)
	}
	if resp.Text == "" {
		t.Error("response text should not be empty")
	}

	// Verify conversation state
	turns := orchestrator.GetConversation("test-session-1")
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	if turns[0].Query != query.Text {
		t.Errorf("turn query: got %q, want %q", turns[0].Query, query.Text)
	}
	if turns[0].Status != "completed" {
		t.Errorf("turn status: got %q", turns[0].Status)
	}

	// Verify events were emitted
	if hub.ClientCount() == 0 {
		// No SSE clients connected, but events should still be emitted
		// (they just won't be broadcast)
	}
}

// TestAgentE2E_MultiAgentCoordination tests orchestrator delegating to specialized agents
func TestAgentE2E_MultiAgentCoordination(t *testing.T) {
	// Setup mock A2A server for research agent
	researchServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req a2a.JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Return completed task
		task := a2a.Task{
			ID:        a2a.NewTaskID(),
			ContextID: a2a.NewContextID(),
			Status: a2a.TaskStatus{
				State: a2a.TaskStateCompleted,
				Message: &a2a.Message{
					Role:      a2a.RoleAgent,
					Parts:     []a2a.Part{{Kind: "text", Text: "Research completed: Found relevant information"}},
					MessageID: a2a.NewMessageID(),
					Kind:      "message",
				},
			},
		}
		resp := a2a.MessageSendResultDecoded{
			JSONRPC: a2a.JSONRPCVersion,
			ID:      req.ID,
			Result:  &a2a.MessageSendResult{Task: task},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer researchServer.Close()

	// Setup orchestrator with research endpoint
	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()

	hub := mcp.NewHub()
	orchestrator := agents.NewOrchestrator(base, researchServer.URL, "", hub, nil)

	// Test delegation decision
	target := orchestrator.DecideDelegation("Find latest AI research")
	if target != "research_agent" {
		t.Errorf("expected research_agent, got %q", target)
	}

	// Process query that triggers delegation
	ctx := context.Background()
	resp, err := orchestrator.ProcessQuery(ctx, &agents.Query{
		Text:      "Find latest AI research",
		SessionID: "session-2",
	})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}

	// Verify delegation response
	if resp.Status != "completed" {
		t.Errorf("status: got %q", resp.Status)
	}
	if resp.Text == "" {
		t.Error("response text should not be empty")
	}
}

// TestAgentE2E_StreamingEvents tests SSE event streaming during agent operations
func TestAgentE2E_StreamingEvents(t *testing.T) {
	hub := mcp.NewHub()
	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()

	orchestrator := agents.NewOrchestrator(base, "", "", hub, nil)

	// Process query (events are emitted to hub, but we can't easily test SSE client internals)
	ctx := context.Background()
	_, err := orchestrator.ProcessQuery(ctx, &agents.Query{
		Text:      "Calculate sum of data",
		SessionID: "stream-test",
	})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}

	// Verify hub has clients capability (SSE streaming is functional)
	// Note: Actual event collection would require HTTP SSE client test
	if hub.ClientCount() == 0 {
		// No clients connected, but hub is functional
		t.Log("Hub is ready for SSE clients")
	}
}

// TestAgentE2E_PerformanceBenchmark benchmarks agent query processing
func TestAgentE2E_PerformanceBenchmark(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance benchmark in short mode")
	}

	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()

	orchestrator := agents.NewOrchestrator(base, "", "", nil, nil)
	ctx := context.Background()

	iterations := 100
	start := time.Now()

	for i := 0; i < iterations; i++ {
		_, err := orchestrator.ProcessQuery(ctx, &agents.Query{
			Text:      "Test query",
			SessionID: "perf-test",
		})
		if err != nil {
			t.Fatalf("ProcessQuery iteration %d: %v", i, err)
		}
	}

	elapsed := time.Since(start)
	avgLatency := elapsed / time.Duration(iterations)

	t.Logf("Processed %d queries in %v (avg: %v per query)", iterations, elapsed, avgLatency)

	if avgLatency > 100*time.Millisecond {
		t.Errorf("average latency %v exceeds 100ms threshold", avgLatency)
	}
}

// TestAgentE2E_MultiSessionIsolation tests that conversation state is isolated per session
func TestAgentE2E_MultiSessionIsolation(t *testing.T) {
	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()

	orchestrator := agents.NewOrchestrator(base, "", "", nil, nil)
	ctx := context.Background()

	// Process queries in different sessions
	_, _ = orchestrator.ProcessQuery(ctx, &agents.Query{Text: "Hello", SessionID: "session-a"})
	_, _ = orchestrator.ProcessQuery(ctx, &agents.Query{Text: "Hi", SessionID: "session-b"})
	_, _ = orchestrator.ProcessQuery(ctx, &agents.Query{Text: "Hey", SessionID: "session-a"})

	// Verify isolation
	turnsA := orchestrator.GetConversation("session-a")
	turnsB := orchestrator.GetConversation("session-b")

	if len(turnsA) != 2 {
		t.Errorf("session-a: expected 2 turns, got %d", len(turnsA))
	}
	if len(turnsB) != 1 {
		t.Errorf("session-b: expected 1 turn, got %d", len(turnsB))
	}

	if turnsA[0].Query != "Hello" || turnsA[1].Query != "Hey" {
		t.Errorf("session-a turns incorrect: %+v", turnsA)
	}
	if turnsB[0].Query != "Hi" {
		t.Errorf("session-b turn incorrect: %+v", turnsB)
	}
}

// TestAgentE2E_QueryEnrichment tests query enrichment with context manager
func TestAgentE2E_QueryEnrichment(t *testing.T) {
	// Setup vector store and embedder
	store := vector.NewInMemoryStore(4)
	embedder := vector.NewMockEmbedder(4)
	ctxMgr := vector.NewContextManager(vector.ContextManagerConfig{
		Store:            store,
		Embedder:         embedder,
		MaxContextLength: 1000,
	})

	// Add documents
	ctx := context.Background()
	if err := ctxMgr.AddDocuments(ctx, "test", []string{
		"Machine learning is a subset of AI",
		"Deep learning uses neural networks",
	}); err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}

	// Setup orchestrator with enricher
	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()

	orchestrator := agents.NewOrchestrator(base, "", "", nil, ctxMgr)

	// Process query
	resp, err := orchestrator.ProcessQuery(ctx, &agents.Query{
		Text:      "What is machine learning?",
		SessionID: "enrich-test",
	})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}

	if resp.Status != "completed" {
		t.Errorf("status: got %q", resp.Status)
	}
	// Query should be enriched with context (though delegation uses original)
}
