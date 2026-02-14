// Package registry implements agent discovery and registration for the A2A system,
// enabling dynamic agent lookup by capability and health monitoring.
//
// # Overview
//
// The registry provides a centralized directory of available agents, allowing the
// orchestrator to discover and communicate with specialized agents based on their
// declared capabilities. It supports health checking to ensure agents are reachable
// before delegation.
//
// # Core Concepts
//
// Agent Registry: In-memory directory of agents
//   - Stores agent metadata (ID, name, endpoint, capabilities)
//   - Supports capability-based lookup
//   - Integrates health checking for availability
//   - Thread-safe concurrent access
//
// AgentInfo: Agent metadata structure
//   - ID: Unique identifier
//   - Name: Human-readable name
//   - Endpoint: A2A base URL for communication
//   - Capabilities: Array of capability strings
//   - RegisteredAt: Registration timestamp
//
// HealthChecker: Interface for agent health verification
//   - CheckHealth: Verifies agent is reachable and responsive
//   - Implemented by transport.HTTPHealthChecker
//   - Optional (can be nil for testing)
//
// # Design Decisions
//
// 1. In-Memory Registry: Simple implementation for MVP because:
//   - Fast lookups (O(1) by ID, O(n) by capability)
//   - No external dependencies
//   - Sufficient for single-server deployment
//   - Can be replaced with distributed registry (etcd, Consul) later
//
// 2. Capability-Based Discovery: Agents declare capabilities for:
//   - Flexible agent selection by orchestrator
//   - Support for multiple agents with same capability
//   - Easy addition of new capabilities
//   - No hardcoded agent types
//
// 3. Separate Health Checker: Health checking separated from registry because:
//   - Registry focuses on metadata management
//   - Health checking can use different transports
//   - Easy to mock for testing
//   - Allows custom health check strategies
//
// 4. Dual Indexing: Maintains both ID and capability indexes for:
//   - Fast lookup by ID: O(1)
//   - Fast lookup by capability: O(n) where n = agents with capability
//   - Efficient updates without full rebuild
//
// 5. Optional Health Checker: Health checking is optional to:
//   - Allow testing without network calls
//   - Support scenarios where health checks aren't needed
//   - Fail gracefully when checker is nil
//
// # Usage Example
//
//	// Create registry with health checker
//	checker := transport.NewHTTPHealthChecker()
//	registry := registry.New(checker)
//
//	// Register agents
//	registry.Register(registry.AgentInfo{
//	    ID:           "research-1",
//	    Name:         "Research Agent",
//	    Endpoint:     "http://localhost:9001",
//	    Capabilities: []string{"web_search", "summarization"},
//	})
//
//	// Find agents by capability
//	agents := registry.FindByCapability("web_search")
//	for _, agent := range agents {
//	    fmt.Printf("Found: %s at %s\n", agent.Name, agent.Endpoint)
//	}
//
//	// Check agent health
//	if err := registry.CheckHealth(ctx, "research-1"); err != nil {
//	    log.Printf("Agent unhealthy: %v", err)
//	}
//
// # Agent Discovery Flow
//
//  1. Orchestrator needs capability (e.g., "web_search")
//  2. Calls registry.FindByCapability("web_search")
//  3. Registry returns all agents with that capability
//  4. Orchestrator selects agent (round-robin, load-based, etc.)
//  5. Optionally checks health before delegation
//  6. Sends A2A message to selected agent's endpoint
//
// # Registration Patterns
//
// Static Registration: Agents registered at startup
//   - Simple and predictable
//   - Suitable for fixed agent topology
//   - Used in current MVP implementation
//
// Dynamic Registration: Agents register themselves
//   - Agents call registry on startup
//   - Supports auto-scaling and service discovery
//   - Requires registry HTTP endpoints (future enhancement)
//
// # Thread Safety
//
// Registry is fully thread-safe:
//   - Uses sync.RWMutex for concurrent access
//   - Multiple goroutines can query simultaneously
//   - Writes are serialized, reads are parallel
//   - Safe for use in HTTP handlers
//
// # Capability Strings
//
// Standard capabilities defined in agents package:
//   - web_search: Web search and information retrieval
//   - summarization: Text summarization
//   - database_query: Database access and queries
//   - computation: Mathematical and data computation
//   - calendar: Calendar and scheduling operations
//   - file_processing: File operations and transformations
//   - formatting: Text and data formatting
//   - transformations: Data transformations
//
// Custom capabilities can be defined as needed.
//
// # Health Checking Strategy
//
// Health checks verify agent availability:
//   - Performed on-demand (not continuous polling)
//   - Short timeout (5s) for fast failure detection
//   - Tries multiple endpoints for compatibility
//   - Returns error if agent is unreachable
//
// Health check flow:
//  1. Try /.well-known/agent.json (A2A standard)
//  2. Try /health (common convention)
//  3. Try base URL (fallback)
//  4. Return error if all fail
//
// # Performance Characteristics
//
//   - Register: O(1) with O(k) capability indexing where k = capabilities
//   - Unregister: O(1) with O(k) capability cleanup
//   - Get by ID: O(1) hash lookup
//   - FindByCapability: O(n) where n = agents with capability
//   - List: O(n) where n = total agents
//   - Memory: O(n * k) for dual indexing
//
// # Testing
//
// Comprehensive test coverage:
//   - agent_registry_test.go: Registration, lookup, health checks
//   - Tests capability indexing and updates
//   - Tests concurrent access patterns
//
// # Integration Points
//
// Registry integrates with:
//   - Orchestrator: For agent discovery and selection
//   - Transport: For health checking via HTTP
//   - Agents: For capability declaration
//   - Config: For initial agent registration
//
// # Future Enhancements
//
// - Distributed registry (etcd, Consul, Kubernetes service discovery)
// - Agent heartbeat and automatic deregistration
// - Load-based agent selection
//   - Agent metrics (response time, queue depth, success rate)
//
// - Agent versioning and compatibility checking
// - Capability negotiation and feature flags
// - Agent groups and hierarchies
// - Geographic/zone-aware routing
// - Circuit breaker integration per agent
// - Agent metadata (tags, labels, annotations)
package registry
