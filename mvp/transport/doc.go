// Package transport implements HTTP-based transport for the A2A protocol,
// providing client and server functionality for agent-to-agent communication.
//
// # Overview
//
// This package bridges the A2A protocol types (defined in ../a2a) with HTTP transport,
// enabling agents to communicate over HTTP/HTTPS. It provides an HTTP client for sending
// A2A messages and utilities for health checking remote agents.
//
// # Core Components
//
// Client: HTTP client for A2A communication
//   - Sends message/send requests to remote agents
//   - Handles JSON-RPC 2.0 request/response format
//   - Configurable timeout (default 30s)
//   - Automatic error handling and response parsing
//
// HTTPHealthChecker: Agent health verification
//   - Checks agent availability via HTTP GET
//   - Tries multiple endpoints (/.well-known/agent.json, /health, base URL)
//   - Configurable timeout (default 5s)
//   - Used by registry for agent discovery
//
// # Design Decisions
//
// 1. HTTP as Primary Transport: HTTP/HTTPS chosen for:
//   - Universal support and tooling
//   - Easy debugging with standard HTTP tools
//   - Built-in security via HTTPS
//   - Load balancer and proxy compatibility
//   - No persistent connection overhead
//
// 2. Separate Client/Protocol: Transport layer separated from protocol types to:
//
//   - Allow protocol evolution without transport changes
//
//   - Enable multiple transport implementations (HTTP, gRPC, WebSocket)
//
//   - Simplify testing with mock transports
//
//   - Follow single responsibility principle
//
//     3. Multiple Health Check Endpoints: Tries multiple URLs to accommodate different
//     agent implementations and deployment scenarios. Follows A2A well-known path
//     convention first, then falls back to common patterns.
//
//     4. Configurable Timeouts: Separate timeouts for regular operations (30s) and
//     health checks (5s) to balance responsiveness and reliability.
//
//     5. Error Classification: Returns structured errors that can be classified by
//     the errhandling package for proper HTTP status code mapping.
//
// # HTTP Request Format
//
// A2A messages are sent as HTTP POST requests:
//
//	POST /a2a HTTP/1.1
//	Host: agent.example.com
//	Content-Type: application/json
//	Accept: application/json
//
//	{
//	  "jsonrpc": "2.0",
//	  "id": "request-uuid",
//	  "method": "message/send",
//	  "params": {
//	    "message": {
//	      "role": "user",
//	      "parts": [{"kind": "text", "text": "query"}],
//	      "messageId": "msg-uuid",
//	      "kind": "message"
//	    }
//	  }
//	}
//
// # HTTP Response Format
//
// Successful responses return task information:
//
//	HTTP/1.1 200 OK
//	Content-Type: application/json
//
//	{
//	  "jsonrpc": "2.0",
//	  "id": "request-uuid",
//	  "result": {
//	    "task": {
//	      "id": "task-uuid",
//	      "contextId": "context-uuid",
//	      "status": {
//	        "state": "running",
//	        "message": {...}
//	      }
//	    }
//	  }
//	}
//
// # Error Handling
//
// The client handles three types of errors:
//
//  1. Network errors: Connection failures, timeouts, DNS issues
//     Returns error with context for retry logic
//
//  2. HTTP errors: Non-200 status codes
//     Returns ErrNonOKStatus with status code and body
//
//  3. JSON-RPC errors: Protocol-level errors
//     Returns ErrRPCError with error code and message
//
// # Usage Example
//
//	// Create client
//	client := transport.NewClient()
//
//	// Send message to agent
//	task, err := client.SendMessage(ctx, "http://agent:8080/a2a", "Find AI research")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Check task status
//	fmt.Printf("Task %s is %s\n", task.ID, task.Status.State)
//
// # Health Checking
//
//	// Create health checker
//	checker := transport.NewHTTPHealthChecker()
//
//	// Check agent health
//	if err := checker.CheckHealth(ctx, "http://agent:8080"); err != nil {
//	    log.Printf("Agent unhealthy: %v", err)
//	}
//
// # Integration with Registry
//
// The HTTPHealthChecker implements the registry.HealthChecker interface,
// allowing the agent registry to verify agent availability:
//
//	registry := registry.New(transport.NewHTTPHealthChecker())
//	registry.Register(agentInfo)
//	err := registry.CheckHealth(ctx, agentID)
//
// # Thread Safety
//
// Client and HTTPHealthChecker are thread-safe and can be used concurrently
// from multiple goroutines. The underlying http.Client handles connection
// pooling and concurrent requests safely.
//
// # Performance Considerations
//
// - HTTP client reuses connections via keep-alive
// - Default timeout (30s) prevents indefinite blocking
// - Health checks use shorter timeout (5s) for faster failure detection
// - Consider connection pooling for high-throughput scenarios
// - Use context cancellation for request cancellation
//
// # Testing
//
// Comprehensive test coverage:
//   - a2a_protocol_test.go: Client functionality and error handling
//   - Uses httptest for deterministic HTTP testing
//   - Tests timeout behavior, error cases, and response parsing
//
// # Future Enhancements
//
// - gRPC transport implementation
// - WebSocket transport for bidirectional communication
// - HTTP/2 support for multiplexing
// - Request/response compression
// - Automatic retry with exponential backoff
// - Circuit breaker integration
// - Request tracing and metrics
// - mTLS support for authentication
package transport
