package agents

import "context"

// Data agent capabilities (from spec).
const (
	CapDatabaseQuery = "database_query"
	CapComputation   = "computation"
)

// DefaultDataCapabilities is the default capability list for the data agent.
var DefaultDataCapabilities = []string{CapDatabaseQuery, CapComputation}

// DataAgent performs structured data lookups, database queries, and local computation.
type DataAgent struct {
	*Base
}

// NewDataAgent creates a data agent with the given base.
// Use DefaultDataCapabilities when building the base if not from config.
func NewDataAgent(base *Base) *DataAgent {
	return &DataAgent{Base: base}
}

// ProcessQuery handles a data intent query. Skeleton: returns placeholder.
func (d *DataAgent) ProcessQuery(ctx context.Context, query *Query) (*Response, error) {
	if err := d.Health(ctx); err != nil {
		return &Response{Status: "failed", Error: err.Error()}, err
	}
	d.Logger().Info("data_query_received", "query", query.Text)
	// TODO: MCP tools for database_query, computation
	return &Response{
		Text:   "[Data Agent] Skeleton response for: " + query.Text,
		Status: "completed",
	}, nil
}

// Health delegates to Base.
func (d *DataAgent) Health(ctx context.Context) error {
	return d.Base.Health(ctx)
}
