package mcp

import (
	"context"
	"fmt"
)

// WebSearchTool is a mock web search tool for MCP.
type WebSearchTool struct{}

// Metadata returns the MCP tool definition for web search.
func (WebSearchTool) Metadata() ToolDef {
	return ToolDef{
		Name:        "web_search",
		Description: "Search the web for a query (mock implementation).",
		InputSchema: InputSchema{
			Type: "object",
			Properties: map[string]SchemaProp{
				"query": {
					Type:        "string",
					Description: "Search query string",
				},
				"max_results": {
					Type:        "number",
					Description: "Maximum number of results to return (default 5)",
				},
			},
			Required: []string{"query"},
		},
	}
}

// Invoke runs a mock web search and returns placeholder results.
func (WebSearchTool) Invoke(ctx context.Context, arguments map[string]any) ([]ContentItem, bool, error) {
	query, err := ValidateRequiredString(arguments, "query")
	if err != nil {
		return []ContentItem{{Type: "text", Text: err.Error()}}, true, nil
	}
	maxResults := OptionalInt(arguments, "max_results", 5)
	if maxResults < 1 || maxResults > 20 {
		maxResults = 5
	}
	// Mock result
	text := fmt.Sprintf("Mock web search for: %q\n\nReturned %d mock result(s).\n"+
		"1. Example result 1 (mock)\n2. Example result 2 (mock)\n3. Example result 3 (mock)",
		query, maxResults)
	return []ContentItem{{Type: "text", Text: text}}, false, nil
}
