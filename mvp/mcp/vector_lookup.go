package mcp

import (
	"context"
	"fmt"
	"strings"

	"mvp/vector"
)

// VectorLookupTool is a vector similarity lookup tool for MCP (mock when Store/Embedder are nil).
type VectorLookupTool struct {
	Store    vector.Store
	Embedder vector.Embedder
}

// Metadata returns the MCP tool definition for vector lookup.
func (t VectorLookupTool) Metadata() ToolDef {
	return ToolDef{
		Name:        "vector_lookup",
		Description: "Look up similar items in a vector store by query text.",
		InputSchema: InputSchema{
			Type: "object",
			Properties: map[string]SchemaProp{
				"query": {
					Type:        "string",
					Description: "Query text to find similar content",
				},
				"top_k": {
					Type:        "number",
					Description: "Number of nearest neighbors to return (default 5)",
				},
				"namespace": {
					Type:        "string",
					Description: "Optional namespace/collection name",
				},
			},
			Required: []string{"query"},
		},
	}
}

// Invoke runs vector lookup; uses real store when set, otherwise returns mock result.
func (t VectorLookupTool) Invoke(ctx context.Context, arguments map[string]any) ([]ContentItem, bool, error) {
	query, err := ValidateRequiredString(arguments, "query")
	if err != nil {
		return []ContentItem{{Type: "text", Text: err.Error()}}, true, nil
	}
	topK := OptionalInt(arguments, "top_k", 5)
	if topK < 1 || topK > 50 {
		topK = 5
	}
	namespace := OptionalString(arguments, "namespace", "default")

	if t.Store != nil && t.Embedder != nil {
		queryVec, err := t.Embedder.Embed(query)
		if err != nil {
			return []ContentItem{{Type: "text", Text: "embedding failed: " + err.Error()}}, true, nil
		}
		results, err := t.Store.Search(ctx, namespace, queryVec, topK)
		if err != nil {
			return []ContentItem{{Type: "text", Text: "search failed: " + err.Error()}}, true, nil
		}
		var b strings.Builder
		for i, r := range results {
			if i > 0 {
				b.WriteString("\n\n")
			}
			b.WriteString(fmt.Sprintf("[%.3f] %s", r.Score, r.Document.Text))
		}
		if b.Len() == 0 {
			b.WriteString("No similar items found.")
		}
		return []ContentItem{{Type: "text", Text: b.String()}}, false, nil
	}

	// Mock when store/embedder not set
	text := fmt.Sprintf("Mock vector lookup for query: %q\nnamespace: %s\ntop_k: %d\n\n"+
		"Returned %d mock similar item(s) (mock implementation).",
		query, namespace, topK, topK)
	return []ContentItem{{Type: "text", Text: text}}, false, nil
}
