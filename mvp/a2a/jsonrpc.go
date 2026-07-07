package a2a

// JSONRPCVersion is the JSON-RPC 2.0 version string.
const JSONRPCVersion = "2.0"

// JSONRPCRequest represents a JSON-RPC 2.0 request.
type JSONRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"` // string or number
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response (result or error).
type JSONRPCResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *RPCError `json:"error,omitempty"`
}

// RPCError is the JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// MessageSendParams are the params for method "message/send".
type MessageSendParams struct {
	Message  Message       `json:"message"`
	Metadata map[string]any `json:"metadata,omitempty"`
	// Optional: continue existing task
	TaskID      string `json:"taskId,omitempty"`
	ContextID   string `json:"contextId,omitempty"`
	HistoryLength int   `json:"historyLength,omitempty"`
}

// MessageSendResult is the result of "message/send" (the Task).
type MessageSendResult struct {
	Task Task `json:"task"`
}

// NewMessageSendRequest builds a JSON-RPC request for message/send.
func NewMessageSendRequest(id any, params MessageSendParams) JSONRPCRequest {
	return JSONRPCRequest{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Method:  "message/send",
		Params:  params,
	}
}

// MessageSendResultDecoded is used when unmarshaling JSON-RPC response
// so that Result is decoded into Task directly.
type MessageSendResultDecoded struct {
	JSONRPC string             `json:"jsonrpc"`
	ID      any                `json:"id,omitempty"`
	Result  *MessageSendResult `json:"result,omitempty"`
	Error   *RPCError          `json:"error,omitempty"`
}
