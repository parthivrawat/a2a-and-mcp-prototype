// Package agents implements the multi-agent orchestration system for the A2A + MCP MVP.
//
// # Overview
//
// This package provides a hierarchical agent architecture where a primary orchestrator
// delegates tasks to specialized agents based on query intent and agent capabilities.
// All agents share a common interface and base implementation for lifecycle management,
// health checks, and logging.
//
// # Architecture
//
// The agent system follows a hub-and-spoke pattern:
//
//	User Query → Orchestrator → [Research | Data | Utility] Agents → Tools/Resources
//
// The orchestrator analyzes incoming queries and decides whether to:
//   - Handle directly (simple queries)
//   - Delegate to a specialized agent (complex queries requiring specific capabilities)
//   - Invoke MCP tools (when tool discovery is needed)
//
// # Core Concepts
//
// Agent Interface: All agents implement the Agent interface, providing:
//   - Name() and Capabilities() for identification and discovery
//   - Start() and Stop() for lifecycle management
//   - Running() for health checks
//   - ProcessQuery() for query handling
//   - Health() for readiness verification
//
// Base Agent: The Base struct provides common functionality:
//   - Lifecycle state management (running/stopped)
//   - Logger integration for structured logging
//   - Capability declaration for agent registry
//   - Thread-safe state access via mutex
//
// Orchestrator: The primary user-facing agent that:
//   - Receives all user queries
//   - Maintains conversation state per session
//   - Decides delegation strategy based on keywords
//   - Enriches queries with vector context when available
//   - Emits SSE events for real-time monitoring
//
// Specialized Agents: Domain-specific agents with focused capabilities:
//   - ResearchAgent: web_search, summarization
//   - DataAgent: database_query, computation
//   - UtilityAgent: calendar, file_processing, formatting, transformations
//
// # Design Decisions
//
//  1. Interface-Based Design: All agents implement the Agent interface to enable
//     polymorphic handling, easy testing with mocks, and future extensibility.
//
//  2. Embedding Pattern: Specialized agents embed *Base to inherit common functionality
//     while maintaining their own specific behavior. This follows Go's composition
//     over inheritance principle.
//
//  3. Keyword-Based Delegation: The orchestrator uses simple keyword matching for
//     delegation decisions in the MVP. This can be replaced with LLM-based reasoning
//     in production without changing the interface.
//
//  4. Session Isolation: Conversation state is maintained per session ID, ensuring
//     multi-user support and preventing state leakage between conversations.
//
//  5. Optional Dependencies: Components like QueryEnricher and EventEmitter are
//     optional interfaces, allowing the system to function without vector memory
//     or SSE streaming when not needed.
//
//  6. Mock Delegation: Current implementation uses mock A2A calls (returns placeholder
//     responses) to demonstrate the architecture. Real A2A transport can be integrated
//     by using the transport.Client in ProcessQuery.
//
// # Usage Example
//
//	// Create base agent
//	base := agents.NewBase("orchestrator", "http://localhost:8080", nil, nil)
//	base.Start()
//	defer base.Stop()
//
//	// Create orchestrator with optional SSE hub and context enricher
//	hub := mcp.NewHub()
//	enricher := vector.NewContextManager(config)
//	orch := agents.NewOrchestrator(base, researchURL, dataURL, hub, enricher)
//
//	// Process query
//	resp, err := orch.ProcessQuery(ctx, &agents.Query{
//	    Text:      "Find latest AI research",
//	    SessionID: "user-123",
//	})
//
// # Thread Safety
//
// All agent implementations are thread-safe:
//   - Base uses sync.RWMutex for state access
//   - Orchestrator's conversation state uses sync.RWMutex
//   - Multiple goroutines can safely call ProcessQuery concurrently
//
// # Testing
//
// The package includes comprehensive tests:
//   - agent_test.go: Unit tests for base agent functionality
//   - orchestrator_sse_test.go: SSE event emission tests
//   - testutil.go: Mock implementations and test helpers
//
// # Future Enhancements
//
// - LLM-based delegation decisions (replace keyword matching)
// - Real A2A protocol calls (replace mock responses)
// - Agent capability negotiation
// - Dynamic agent registration/discovery
// - Agent-to-agent context passing
// - Distributed agent deployment
package agents
