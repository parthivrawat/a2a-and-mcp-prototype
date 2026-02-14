package agents

import "context"

// Utility agent capabilities (from spec).
const (
	CapCalendar   = "calendar"
	CapFile       = "file_processing"
	CapFormatting = "formatting"
	CapTransform  = "transformations"
)

// DefaultUtilityCapabilities is the default capability list for the utility agent.
var DefaultUtilityCapabilities = []string{CapCalendar, CapFile, CapFormatting, CapTransform}

// UtilityAgent handles calendar, file processing, formatting, and transformations.
type UtilityAgent struct {
	*Base
}

// NewUtilityAgent creates a utility agent with the given base.
// Use DefaultUtilityCapabilities when building the base if not from config.
func NewUtilityAgent(base *Base) *UtilityAgent {
	return &UtilityAgent{Base: base}
}

// ProcessQuery handles a utility intent query. Skeleton: returns placeholder.
func (u *UtilityAgent) ProcessQuery(ctx context.Context, query *Query) (*Response, error) {
	if err := u.Health(ctx); err != nil {
		return &Response{Status: "failed", Error: err.Error()}, err
	}
	u.Logger().Info("utility_query_received", "query", query.Text)
	// TODO: MCP tools for calendar, file, formatting, transform
	return &Response{
		Text:   "[Utility Agent] Skeleton response for: " + query.Text,
		Status: "completed",
	}, nil
}

// Health delegates to Base.
func (u *UtilityAgent) Health(ctx context.Context) error {
	return u.Base.Health(ctx)
}
