package mcp

import "context"

// Tool is the interface that all MCP tools must implement.
// Metadata returns the tool definition for discovery; Invoke runs the tool.
type Tool interface {
	// Metadata returns the MCP tool definition (name, description, inputSchema).
	Metadata() ToolDef
	// Invoke runs the tool with the given arguments. Returns content and whether the result is an error.
	Invoke(ctx context.Context, arguments map[string]any) ([]ContentItem, bool, error)
}
