// Package a2a implements the Agent-to-Agent (A2A) protocol for inter-agent communication,
// providing message types, JSON-RPC 2.0 payloads, validation, and ID generation.
//
// # Overview
//
// The A2A protocol enables agents to communicate with each other using a standardized
// message format. Agents can send messages, receive tasks, track task status, and exchange
// artifacts. The protocol is transport-agnostic but typically uses HTTP/HTTPS.
//
// # Protocol Design
//
// The A2A protocol is built on JSON-RPC 2.0 and defines:
//   - Message structure for agent communication
//   - Task lifecycle (pending → running → completed/failed/rejected)
//   - Artifact exchange for sharing results
//   - Context management for conversation continuity
//   - Validation rules for message integrity
//
// # Core Types
//
// Message: The fundamental unit of agent communication
//   - Role: Identifies sender (user, agent, system)
//   - Parts: Array of content pieces (text, image, resource)
//   - MessageID: Unique identifier for tracking
//   - Kind: Message type (message, error, etc.)
//
// Task: Represents work assigned to an agent
//   - ID: Unique task identifier
//   - ContextID: Links related tasks in a conversation
//   - Status: Current state and progress information
//   - Artifacts: Results produced by the task
//
// TaskStatus: Tracks task execution state
//   - State: pending, running, completed, failed, rejected
//   - Message: Optional status update message
//   - Progress: Optional completion percentage
//
// Part: Content piece within a message
//   - Kind: text, image, resource
//   - Text: For text content
//   - Data: For binary/encoded content
//   - MimeType: Content type specification
//
// # JSON-RPC Integration
//
// The protocol uses JSON-RPC 2.0 for request/response structure:
//
//	Request Format:
//	  {
//	    "jsonrpc": "2.0",
//	    "id": "request-uuid",
//	    "method": "message/send",
//	    "params": {
//	      "message": {...}
//	    }
//	  }
//
//	Response Format:
//	  {
//	    "jsonrpc": "2.0",
//	    "id": "request-uuid",
//	    "result": {
//	      "task": {...}
//	    }
//	  }
//
//	Error Format:
//	  {
//	    "jsonrpc": "2.0",
//	    "id": "request-uuid",
//	    "error": {
//	      "code": -32600,
//	      "message": "Invalid Request",
//	      "data": {...}
//	    }
//	  }
//
// # Message Flow
//
// Typical agent-to-agent interaction:
//
//  1. Agent A creates a message with user query
//  2. Agent A sends message/send request to Agent B
//  3. Agent B validates message and creates task
//  4. Agent B returns task with "pending" or "running" state
//  5. Agent B processes the task asynchronously
//  6. Agent B updates task status to "completed" with artifacts
//  7. Agent A polls or receives notification of completion
//
// # Task Lifecycle
//
// Tasks progress through these states:
//
//	pending → running → completed
//	                 → failed
//	                 → rejected
//
//	- pending: Task accepted but not yet started
//	- running: Task is being processed
//	- completed: Task finished successfully with artifacts
//	- failed: Task encountered an error during processing
//	- rejected: Task was rejected (invalid, unsupported, etc.)
//
// # Validation
//
// The package provides comprehensive validation:
//   - Message structure validation (required fields, valid roles)
//   - Part validation (valid kinds, required content)
//   - Task validation (valid states, required IDs)
//   - ID format validation (UUID v4)
//
// Validation errors are returned with descriptive messages to aid debugging.
//
// # ID Generation
//
// The package generates UUIDs for:
//   - Message IDs: Unique identifier for each message
//   - Task IDs: Unique identifier for each task
//   - Context IDs: Groups related tasks in a conversation
//
// All IDs use UUID v4 format for global uniqueness and collision resistance.
//
// # Design Decisions
//
//  1. JSON-RPC 2.0 Foundation: Provides standardized request/response structure,
//     error handling, and request correlation via ID field. Widely supported and
//     well-understood protocol.
//
//  2. Message Parts Array: Supports multimodal content (text + images + resources)
//     in a single message. Enables rich agent interactions beyond plain text.
//
//  3. Task-Based Model: Separates message sending from task execution. Allows
//     asynchronous processing, progress tracking, and result retrieval.
//
//  4. Context ID for Conversations: Links related tasks together, enabling
//     conversation continuity and context sharing across multiple interactions.
//
//  5. Artifact System: Structured way to return results with metadata. Supports
//     multiple artifacts per task for complex outputs.
//
//  6. Explicit State Machine: Clear task states prevent ambiguity about task
//     status. Terminal states (completed/failed/rejected) are clearly defined.
//
//  7. Role-Based Messages: Distinguishes between user, agent, and system messages
//     for proper attribution and handling.
//
//  8. Validation at Boundaries: Validates all incoming messages and tasks to
//     fail fast and provide clear error messages rather than propagating invalid
//     data through the system.
//
// # Usage Example
//
//	// Create a message
//	msg := a2a.NewUserMessage("Find information about AI")
//	msg.MessageID = a2a.NewMessageID()
//
//	// Validate message
//	if err := a2a.ValidateMessage(&msg); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Create JSON-RPC request
//	params := a2a.MessageSendParams{Message: msg}
//	req := a2a.NewMessageSendRequest("req-123", params)
//
//	// Create task response
//	task := a2a.Task{
//	    ID:        a2a.NewTaskID(),
//	    ContextID: a2a.NewContextID(),
//	    Status: a2a.TaskStatus{
//	        State: a2a.TaskStateRunning,
//	    },
//	}
//
//	// Validate task
//	if err := a2a.ValidateTask(&task); err != nil {
//	    log.Fatal(err)
//	}
//
// # Transport Integration
//
// This package defines the protocol types. The transport package (../transport)
// provides HTTP client/server implementations for sending A2A messages over HTTP.
//
// The separation allows:
//   - Protocol evolution independent of transport
//   - Multiple transport implementations (HTTP, gRPC, WebSocket)
//   - Easy testing with mock transports
//   - Clear separation of concerns
//
// # Thread Safety
//
// All types in this package are plain data structures (no internal state).
// They are safe to use concurrently as long as they are not mutated after
// creation. For concurrent access, use appropriate synchronization.
//
// # Testing
//
// Comprehensive test coverage:
//   - message_test.go: Message creation and validation
//   - types_test.go: Type definitions and marshaling
//   - validation_test.go: Validation rules and edge cases
//   - jsonrpc_test.go: JSON-RPC request/response handling
//
// # Error Handling
//
// Validation errors are returned as standard Go errors with descriptive messages.
// For transport errors, see the errhandling package which provides classified
// errors with HTTP status codes.
//
// # Future Enhancements
//
// - Streaming support for long-running tasks
// - Task cancellation protocol
// - Task priority and scheduling hints
// - Agent capability negotiation
// - Message encryption and signing
// - Batch message operations
// - Webhook notifications for task completion
package a2a
