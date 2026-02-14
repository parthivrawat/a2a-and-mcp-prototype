package mcp

// RegisterDefaultTools registers the built-in mock tools (web_search, vector_lookup, summarize) with the registry.
// Call this after creating the registry to enable tool discovery and invocation.
func RegisterDefaultTools(reg *Registry) {
	if reg == nil {
		return
	}
	reg.Register(WebSearchTool{})
	reg.Register(VectorLookupTool{})
	reg.Register(SummarizeTool{})
}
