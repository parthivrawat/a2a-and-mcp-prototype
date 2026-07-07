// Package mcp types for MCP protocol (2024-11-05).
package mcp

// ProtocolVersion is the supported MCP protocol version.
const ProtocolVersion = "2024-11-05"

// InitParams is the client payload for initialization.
type InitParams struct {
	ProtocolVersion string                 `json:"protocolVersion"`
	Capabilities    map[string]any          `json:"capabilities,omitempty"`
	ClientInfo      ClientInfo              `json:"clientInfo,omitempty"`
}

// ClientInfo identifies the MCP client.
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitResult is the server response to initialize.
type InitResult struct {
	ProtocolVersion string                 `json:"protocolVersion"`
	Capabilities    InitCapabilities       `json:"capabilities"`
	ServerInfo      ServerInfo             `json:"serverInfo"`
}

// InitCapabilities declares server capabilities.
type InitCapabilities struct {
	Tools *ToolsCapability `json:"tools,omitempty"`
}

// ToolsCapability declares tools support and listChanged.
type ToolsCapability struct {
	ListChanged bool `json:"listChanged"`
}

// ServerInfo identifies the MCP server.
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ToolsListParams are params for tools/list (e.g. cursor for pagination).
type ToolsListParams struct {
	Cursor string `json:"cursor,omitempty"`
}

// ToolsListResult is the result of tools/list.
type ToolsListResult struct {
	Tools      []ToolDef `json:"tools"`
	NextCursor string    `json:"nextCursor,omitempty"`
}

// ToolDef is the MCP tool definition (name, description, inputSchema).
type ToolDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

// InputSchema is JSON Schema for tool parameters.
type InputSchema struct {
	Type       string            `json:"type"` // "object"
	Properties map[string]SchemaProp `json:"properties,omitempty"`
	Required   []string          `json:"required,omitempty"`
}

// SchemaProp describes a single property in the schema.
type SchemaProp struct {
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

// ToolCallParams are params for tools/call.
type ToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

// ToolCallResult is the result of tools/call.
type ToolCallResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError"`
}

// ContentItem is a single piece of tool result content (text, image, resource).
type ContentItem struct {
	Type     string `json:"type"` // "text", "image", "resource"
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// JSONRPCError represents a JSON-RPC 2.0 error response.
type JSONRPCError struct {
	JSONRPC string `json:"jsonrpc"`
	Error   struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    any    `json:"data,omitempty"`
	} `json:"error"`
}
