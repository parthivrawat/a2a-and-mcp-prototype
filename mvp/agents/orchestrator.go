package agents

import (
	"context"
	"strings"
	"sync"

	"mvp/mcp"
)

// QueryEnricher enriches a user query with retrieved context for LLM calls.
type QueryEnricher interface {
	EnrichForLLM(ctx context.Context, query string, topK int, namespace string) (string, error)
}

// MetricsRecorder records agent delegation for metrics (e.g. Prometheus). Optional.
type MetricsRecorder func(agent string, status string)

// Orchestrator is the primary user-facing agent that accepts queries,
// decides between direct answer, MCP tool, or delegation, and maintains conversation state.
type Orchestrator struct {
	*Base
	researchEndpoint string
	dataEndpoint     string
	state            *conversationState
	eventEmitter     mcp.EventEmitter  // optional; when set, reasoning/agent_call/result events are emitted
	queryEnricher    QueryEnricher     // optional; when set, queries are enriched with context before use
	metricsRecorder  MetricsRecorder   // optional; when set, delegations are recorded for metrics
}

// conversationState holds per-session conversation history (in-memory).
type conversationState struct {
	mu     sync.RWMutex
	turns  map[string][]Turn
}

// Turn is one user query + agent response pair.
type Turn struct {
	Query    string
	Response string
	Status   string
}

// NewOrchestrator builds an orchestrator with the given base and optional delegate endpoints.
// eventEmitter may be nil; when set (e.g. mcp.Hub), reasoning, agent_call, and result events are streamed.
// queryEnricher may be nil; when set, queries are enriched with relevant context before delegation/LLM.
func NewOrchestrator(base *Base, researchEndpoint, dataEndpoint string, eventEmitter mcp.EventEmitter, queryEnricher QueryEnricher) *Orchestrator {
	return &Orchestrator{
		Base:             base,
		researchEndpoint: researchEndpoint,
		dataEndpoint:     dataEndpoint,
		state:            &conversationState{turns: make(map[string][]Turn)},
		eventEmitter:     eventEmitter,
		queryEnricher:    queryEnricher,
	}
}

// SetMetricsRecorder sets the optional callback to record agent delegations for metrics.
func (o *Orchestrator) SetMetricsRecorder(f MetricsRecorder) {
	o.metricsRecorder = f
}

// ProcessQuery accepts a user query, applies mock delegation logic, and returns a response.
// Delegation is mock: by keywords we decide target agent; actual A2A call is not implemented yet.
func (o *Orchestrator) ProcessQuery(ctx context.Context, query *Query) (*Response, error) {
	if err := o.Health(ctx); err != nil {
		return &Response{Status: "failed", Error: err.Error()}, err
	}

	q := query.Text
	sessionID := query.SessionID
	if sessionID == "" {
		sessionID = "default"
	}

	// Enrich query with relevant context when enricher is set (for LLM / downstream use).
	if o.queryEnricher != nil {
		enriched, err := o.queryEnricher.EnrichForLLM(ctx, q, 5, "")
		if err == nil && enriched != "" {
			q = enriched
		}
	}

	// Mock delegation decision (uses original query text for keyword matching; enriched q available for LLM).
	target := o.decideDelegation(query.Text)
	o.Logger().Info("delegation_decision", "query", q, "target", target)

	if o.eventEmitter != nil {
		o.eventEmitter.Emit(mcp.StreamEvent{
			Type: mcp.EventReasoning,
			Data: map[string]any{
				"query":  q,
				"target": target,
				"reason": "delegation_decision",
			},
		})
	}

	var resp *Response
	switch target {
	case "research_agent":
		if o.eventEmitter != nil {
			o.eventEmitter.Emit(mcp.StreamEvent{
				Type: mcp.EventAgentCall,
				Data: map[string]any{
					"to":     "research_agent",
					"query":  q,
					"intent": "web_research",
				},
			})
		}
		resp = &Response{
			Text:   "[Mock] Delegated to Research Agent: " + q,
			Status: "completed",
		}
		if o.metricsRecorder != nil {
			o.metricsRecorder("research_agent", "ok")
		}
		o.Logger().Info("agent_request_sent", "to", "research_agent", "intent", "web_research")
	case "data_agent":
		if o.eventEmitter != nil {
			o.eventEmitter.Emit(mcp.StreamEvent{
				Type: mcp.EventAgentCall,
				Data: map[string]any{
					"to":     "data_agent",
					"query":  q,
					"intent": "data_lookup",
				},
			})
		}
		resp = &Response{
			Text:   "[Mock] Delegated to Data Agent: " + q,
			Status: "completed",
		}
		if o.metricsRecorder != nil {
			o.metricsRecorder("data_agent", "ok")
		}
		o.Logger().Info("agent_request_sent", "to", "data_agent", "intent", "data_lookup")
	default:
		resp = &Response{
			Text:   "[Orchestrator] Direct reply to: " + q,
			Status: "completed",
		}
	}

	if o.eventEmitter != nil {
		o.eventEmitter.Emit(mcp.StreamEvent{
			Type: mcp.EventResult,
			Data: map[string]any{
				"session_id": sessionID,
				"query":      q,
				"response":   resp.Text,
				"status":     resp.Status,
				"error":      resp.Error,
			},
		})
	}

	// Update conversation state
	o.state.append(sessionID, q, resp.Text, resp.Status)
	return resp, nil
}

// DecideDelegation returns which agent should handle the query (mock: keyword-based).
// Returns "research_agent", "data_agent", or "direct".
func (o *Orchestrator) decideDelegation(query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	if strings.Contains(q, "research") || strings.Contains(q, "find") || strings.Contains(q, "search") ||
		strings.Contains(q, "web") || strings.Contains(q, "summarize") {
		return "research_agent"
	}
	if strings.Contains(q, "data") || strings.Contains(q, "calculate") || strings.Contains(q, "query") ||
		strings.Contains(q, "database") || strings.Contains(q, "compute") {
		return "data_agent"
	}
	return "direct"
}

// DecideDelegation is the public export for tests (same logic as decideDelegation).
func (o *Orchestrator) DecideDelegation(query string) string {
	return o.decideDelegation(query)
}

// GetConversation returns the conversation history for a session.
func (o *Orchestrator) GetConversation(sessionID string) []Turn {
	return o.state.get(sessionID)
}

func (s *conversationState) append(sessionID, query, response, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turns[sessionID] = append(s.turns[sessionID], Turn{Query: query, Response: response, Status: status})
}

func (s *conversationState) get(sessionID string) []Turn {
	s.mu.RLock()
	defer s.mu.RUnlock()
	turns := s.turns[sessionID]
	if len(turns) == 0 {
		return nil
	}
	out := make([]Turn, len(turns))
	copy(out, turns)
	return out
}
