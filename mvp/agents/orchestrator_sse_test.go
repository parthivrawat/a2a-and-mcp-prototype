package agents

import (
	"context"
	"testing"

	"mvp/mcp"
)

// TestOrchestrator_ProcessQuery_emitsSSEEvents verifies that when an EventEmitter
// is set, ProcessQuery emits reasoning, optional agent_call, and result events.
func TestOrchestrator_ProcessQuery_emitsSSEEvents(t *testing.T) {
	emitter := &MockEventEmitter{}
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	o := NewOrchestrator(base, "http://localhost:9001", "http://localhost:9002", emitter, nil)

	_, err := o.ProcessQuery(context.Background(), &Query{Text: "What is 2+2?", SessionID: "s1"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}

	events := emitter.Events()
	if len(events) < 2 {
		t.Fatalf("expected at least 2 events (reasoning + result), got %d", len(events))
	}
	var gotReasoning, gotResult bool
	for _, ev := range events {
		if ev.Type == mcp.EventReasoning {
			gotReasoning = true
			if ev.Data["target"] != "direct" {
				t.Errorf("reasoning target: got %v want direct", ev.Data["target"])
			}
		}
		if ev.Type == mcp.EventResult {
			gotResult = true
			if ev.Data["status"] != "completed" {
				t.Errorf("result status: got %v want completed", ev.Data["status"])
			}
		}
	}
	if !gotReasoning {
		t.Error("missing reasoning event")
	}
	if !gotResult {
		t.Error("missing result event")
	}
}

// TestOrchestrator_ProcessQuery_emitsAgentCall verifies agent_call event when delegating.
func TestOrchestrator_ProcessQuery_emitsAgentCall(t *testing.T) {
	emitter := &MockEventEmitter{}
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	o := NewOrchestrator(base, "http://localhost:9001", "http://localhost:9002", emitter, nil)

	_, err := o.ProcessQuery(context.Background(), &Query{Text: "Find latest AI research", SessionID: "s1"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}

	events := emitter.Events()
	var gotAgentCall bool
	for _, ev := range events {
		if ev.Type == mcp.EventAgentCall {
			gotAgentCall = true
			if ev.Data["to"] != "research_agent" {
				t.Errorf("agent_call to: got %v want research_agent", ev.Data["to"])
			}
			break
		}
	}
	if !gotAgentCall {
		t.Error("expected agent_call event when delegating to research_agent")
	}
}
