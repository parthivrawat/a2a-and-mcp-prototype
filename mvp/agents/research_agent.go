package agents

import "context"

// Research agent capabilities (from spec).
const (
	CapWebSearch     = "web_search"
	CapSummarization = "summarization"
)

// DefaultResearchCapabilities is the default capability list for the research agent.
var DefaultResearchCapabilities = []string{CapWebSearch, CapSummarization}

// ResearchAgent performs web/tool search, vector context retrieval, and summarization.
type ResearchAgent struct {
	*Base
}

// NewResearchAgent creates a research agent with the given base.
// Use DefaultResearchCapabilities when building the base if not from config.
func NewResearchAgent(base *Base) *ResearchAgent {
	return &ResearchAgent{Base: base}
}

// ProcessQuery handles a research intent query. Skeleton: returns placeholder.
func (r *ResearchAgent) ProcessQuery(ctx context.Context, query *Query) (*Response, error) {
	if err := r.Health(ctx); err != nil {
		return &Response{Status: "failed", Error: err.Error()}, err
	}
	r.Logger().Info("research_query_received", "query", query.Text)
	// TODO: MCP tool discovery and invocation (web_search, vector_lookup, summarize)
	return &Response{
		Text:   "[Research Agent] Skeleton response for: " + query.Text,
		Status: "completed",
	}, nil
}

// Health delegates to Base.
func (r *ResearchAgent) Health(ctx context.Context) error {
	return r.Base.Health(ctx)
}
