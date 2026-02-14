// Package mcp implements the Model Context Protocol (MCP) server specification version 2024-11-05,
// providing dynamic tool discovery, invocation, and real-time event streaming via Server-Sent Events.
//
// # Overview
//
// The MCP package enables agents to dynamically discover and invoke tools without hardcoding
// tool implementations. This decouples agent logic from tool implementations and allows tools
// to be added, removed, or modified without changing agent code.
//
// # Protocol Specification
//
// This implementation follows the MCP 2024-11-05 specification:
//   - JSON-RPC 2.0 style request/response format
//   - Protocol version negotiation during initialization
//   - Capability advertisement (tools, resources, prompts)
//   - Pagination support for large tool lists
//   - Structured error responses with standard error codes
//
// # Core Components
//
// Server: HTTP server exposing MCP endpoints
//   - Handles protocol initialization and version negotiation
//   - Serves tool discovery requests with pagination
//   - Executes tool invocations with timeout and retry support
//   - Optionally streams events via SSE when Hub is configured
//
// Registry: In-memory tool registry for discovery
//   - Stores tool metadata (name, description, input schema)
//   - Supports pagination via cursor-based iteration
//   - Thread-safe concurrent access
//   - Dynamic tool registration/unregistration
//
// Tool Interface: Contract for all MCP tools
//   - Metadata() returns tool definition for discovery
//   - Invoke() executes the tool with given arguments
//   - Returns content items (text, image, resource)
//   - Indicates success/error via isError flag
//
// Hub: SSE event broadcaster for real-time monitoring
//   - Manages multiple concurrent SSE client connections
//   - Broadcasts events to all connected clients
//   - Handles client registration/unregistration
//   - Non-blocking event emission with buffer management
//
// # Endpoints
//
// The Server.Handler() provides these HTTP endpoints:
//
//	POST /mcp/init
//	  Initialize MCP connection, negotiate protocol version, exchange capabilities.
//	  Request: {"protocolVersion":"2024-11-05","clientInfo":{"name":"client","version":"1.0"}}
//	  Response: {"protocolVersion":"2024-11-05","capabilities":{...},"serverInfo":{...}}
//
//	GET /mcp/tools?cursor=<cursor>&limit=<n>
//	  List available tools with pagination support.
//	  Query params: cursor (optional, for pagination), limit (default 100)
//	  Response: {"tools":[...],"nextCursor":"..."}
//
//	POST /mcp/invoke
//	  Invoke a tool by name with arguments.
//	  Request: {"name":"tool_name","arguments":{"param":"value"}}
//	  Response: {"content":[{"type":"text","text":"result"}],"isError":false}
//
//	GET /mcp/events
//	  SSE stream of real-time events (when Server.Hub is set).
//	  Events: reasoning, agent_call, tool_call, result, error, connection
//	  Format: data: {"type":"tool_call","data":{...},"timestamp":"..."}\n\n
//
// # Built-in Tools
//
// The package includes three default tools:
//
//	web_search: Mock web search returning configurable number of results
//	  Arguments: query (string, required), max_results (int, optional, default 5)
//
//	summarize: Text summarization with length control
//	  Arguments: text (string, required), max_sentences (int, optional, default 3)
//
//	vector_lookup: Vector similarity search for context retrieval
//	  Arguments: query (string, required), top_k (int, optional), namespace (string, optional)
//
// Register with: mcp.RegisterDefaultTools(registry)
//
// # Design Decisions
//
//  1. Protocol Version Handling: The server strictly validates protocol versions and rejects
//     unsupported versions. This ensures compatibility and prevents silent failures from
//     version mismatches.
//
//  2. Cursor-Based Pagination: Tool listing uses cursor-based pagination instead of offset-based
//     to handle dynamic tool additions/removals during iteration and improve performance with
//     large tool sets.
//
//  3. Tool Interface Simplicity: Tools implement a minimal interface (Metadata + Invoke) to
//     reduce implementation burden. Complex features like streaming or cancellation can be
//     added via context or optional interfaces.
//
//  4. SSE for Real-time Events: Server-Sent Events chosen over WebSockets for simplicity,
//     unidirectional communication (server→client), and automatic reconnection support in
//     browsers. No bidirectional communication needed for event streaming.
//
//  5. Non-blocking Event Emission: Hub uses buffered channels and drops events when buffers
//     are full to prevent slow clients from blocking the server. This prioritizes server
//     responsiveness over guaranteed event delivery.
//
//  6. Timeout and Retry Support: Server supports configurable timeouts (InvokeTimeout) and
//     optional retry/circuit breaker wrappers (InvokeRunner) to handle flaky tools gracefully.
//
//  7. Error Response Format: Follows JSON-RPC 2.0 error format with standard codes:
//     -32700 (parse error), -32602 (invalid params), -32603 (internal error)
//
//  8. Content Type Flexibility: Tool results use ContentItem array to support multiple
//     content types (text, image, resource) in a single response, enabling rich tool outputs.
//
// # Usage Example
//
//	// Create registry and register tools
//	registry := mcp.NewRegistry()
//	mcp.RegisterDefaultTools(registry)
//
//	// Create server with optional SSE hub
//	server := mcp.NewServer(registry)
//	server.Hub = mcp.NewHub()
//	server.InvokeTimeout = 15 * time.Second
//
//	// Start HTTP server
//	http.Handle("/mcp/", server.Handler())
//	http.ListenAndServe(":8080", nil)
//
// # Custom Tool Implementation
//
//	type MyTool struct{}
//
//	func (t MyTool) Metadata() mcp.ToolDef {
//	    return mcp.ToolDef{
//	        Name:        "my_tool",
//	        Description: "Does something useful",
//	        InputSchema: mcp.InputSchema{
//	            Type: "object",
//	            Properties: map[string]mcp.SchemaProp{
//	                "input": {Type: "string", Description: "Input parameter"},
//	            },
//	            Required: []string{"input"},
//	        },
//	    }
//	}
//
//	func (t MyTool) Invoke(ctx context.Context, args map[string]any) ([]mcp.ContentItem, bool, error) {
//	    input, _ := args["input"].(string)
//	    result := processInput(input)
//	    return []mcp.ContentItem{{Type: "text", Text: result}}, false, nil
//	}
//
//	// Register custom tool
//	registry.Register(MyTool{})
//
// # Thread Safety
//
// All components are thread-safe:
//   - Registry uses sync.RWMutex for concurrent tool access
//   - Hub uses sync.RWMutex for client management
//   - Server can handle concurrent HTTP requests safely
//   - Tools should implement thread-safe Invoke methods
//
// # Event Types
//
// SSE events emitted by the system:
//   - reasoning: Agent decision-making process
//   - agent_call: Agent-to-agent delegation
//   - tool_call: Tool invocation started
//   - result: Operation completed successfully
//   - error: Operation failed with error
//   - connection: Client connected to SSE stream
//
// # Testing
//
// Comprehensive test coverage:
//   - server_test.go: HTTP endpoint tests
//   - registry_test.go: Tool registry tests
//   - sse_test.go: SSE streaming tests
//   - tools_test.go: Built-in tool tests
//   - validation_test.go: Input validation tests
//
// # Performance Considerations
//
// - Tool invocations run in request goroutine (blocking)
// - Use InvokeTimeout to prevent long-running tools from blocking
// - SSE clients use buffered channels (64 events) to handle bursts
// - Registry uses sorted iteration for stable pagination
// - Consider tool result caching for expensive operations
//
// # Future Enhancements
//
// - Resource support (files, URLs, data blobs)
// - Prompt templates for LLM integration
// - Tool result streaming for long operations
// - Tool capability negotiation
// - Authentication and authorization
// - Rate limiting per tool
// - Tool usage metrics and monitoring
package mcp
