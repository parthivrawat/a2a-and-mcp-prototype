package mcp

import (
	"context"
	"fmt"
)

// SummarizeTool is a mock summarization tool for MCP.
type SummarizeTool struct{}

// Metadata returns the MCP tool definition for summarize.
func (SummarizeTool) Metadata() ToolDef {
	return ToolDef{
		Name:        "summarize",
		Description: "Summarize the given text (mock implementation).",
		InputSchema: InputSchema{
			Type: "object",
			Properties: map[string]SchemaProp{
				"text": {
					Type:        "string",
					Description: "Text to summarize",
				},
				"max_sentences": {
					Type:        "number",
					Description: "Maximum number of sentences in summary (default 3)",
				},
			},
			Required: []string{"text"},
		},
	}
}

// Invoke runs a mock summarization and returns placeholder summary.
func (SummarizeTool) Invoke(ctx context.Context, arguments map[string]any) ([]ContentItem, bool, error) {
	text, err := ValidateRequiredString(arguments, "text")
	if err != nil {
		return []ContentItem{{Type: "text", Text: err.Error()}}, true, nil
	}
	maxSentences := OptionalInt(arguments, "max_sentences", 3)
	if maxSentences < 1 || maxSentences > 20 {
		maxSentences = 3
	}
	// Mock summary: echo first 100 chars + placeholder
	inputPreview := text
	if len(inputPreview) > 100 {
		inputPreview = inputPreview[:100] + "..."
	}
	summary := fmt.Sprintf("Mock summary (max_sentences=%d):\n\nInput preview: %s\n\n"+
		"This is a placeholder summary. Real implementation would use an LLM or extractive summarizer.",
		maxSentences, inputPreview)
	return []ContentItem{{Type: "text", Text: summary}}, false, nil
}
