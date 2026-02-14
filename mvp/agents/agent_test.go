package agents

import (
	"context"
	"errors"
	"testing"
)

func TestBase_StartStop(t *testing.T) {
	base := NewBase("test_agent", "http://localhost:9999", []string{"cap1"}, nil)
	if base.Running() {
		t.Fatal("should not be running initially")
	}
	if err := base.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !base.Running() {
		t.Fatal("should be running after Start")
	}
	if err := base.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if base.Running() {
		t.Fatal("should not be running after Stop")
	}
}

func TestBase_StartIdempotent(t *testing.T) {
	base := NewBase("test", "http://localhost:9999", nil, nil)
	if err := base.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := base.Start(); err != nil {
		t.Errorf("second Start should be no-op and return nil, got %v", err)
	}
	base.Stop()
}

func TestBase_StopIdempotent(t *testing.T) {
	base := NewBase("test", "http://localhost:9999", nil, nil)
	if err := base.Stop(); err != nil {
		t.Errorf("Stop when not running should return nil, got %v", err)
	}
	_ = base.Start()
	_ = base.Stop()
	if err := base.Stop(); err != nil {
		t.Errorf("second Stop should return nil, got %v", err)
	}
}

func TestBase_NameEndpointCapabilities(t *testing.T) {
	caps := []string{"cap1", "cap2"}
	base := NewBase("my_agent", "http://localhost:8000", caps, nil)
	if base.Name() != "my_agent" {
		t.Errorf("Name: got %q", base.Name())
	}
	if base.Endpoint() != "http://localhost:8000" {
		t.Errorf("Endpoint: got %q", base.Endpoint())
	}
	got := base.Capabilities()
	if len(got) != 2 || got[0] != "cap1" || got[1] != "cap2" {
		t.Errorf("Capabilities: got %v", got)
	}
	// Capabilities returns a copy; modifying should not affect base
	got[0] = "x"
	if base.Capabilities()[0] != "cap1" {
		t.Error("Capabilities should return a copy")
	}
}

func TestBase_CapabilitiesEmptyNil(t *testing.T) {
	base := NewBase("test", "http://x", []string{}, nil)
	got := base.Capabilities()
	if got != nil {
		t.Errorf("empty capabilities should return nil, got %v", got)
	}
}

func TestBase_NilLoggerUsesStdLogger(t *testing.T) {
	base := NewBase("test", "http://x", nil, nil)
	if base.Logger() == nil {
		t.Fatal("nil logger should be replaced with StdLogger")
	}
}

func TestBase_Health_notRunning(t *testing.T) {
	base := NewBase("test", "http://localhost:9999", nil, nil)
	err := base.Health(context.Background())
	if err != ErrAgentNotRunning {
		t.Errorf("expected ErrAgentNotRunning, got %v", err)
	}
}

func TestBase_Health_running(t *testing.T) {
	base := NewBase("test", "http://localhost:9999", nil, nil)
	_ = base.Start()
	defer base.Stop()
	if err := base.Health(context.Background()); err != nil {
		t.Errorf("Health when running should be nil, got %v", err)
	}
}

func TestOrchestrator_ProcessQuery_direct(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	o := NewOrchestrator(base, "http://localhost:9001", "http://localhost:9002", nil, nil)
	resp, err := o.ProcessQuery(context.Background(), &Query{Text: "What is 2+2?"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}
	if resp.Status != "completed" {
		t.Errorf("status want completed, got %s", resp.Status)
	}
	if resp.Text == "" {
		t.Error("response text should be non-empty")
	}
	if o.DecideDelegation("What is 2+2?") != "direct" {
		t.Error("expected direct for simple query")
	}
}

func TestOrchestrator_ProcessQuery_notRunning(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	o := NewOrchestrator(base, "", "", nil, nil)
	resp, err := o.ProcessQuery(context.Background(), &Query{Text: "hello"})
	if err == nil {
		t.Fatal("expected error when agent not running")
	}
	if resp == nil || resp.Status != "failed" || resp.Error == "" {
		t.Errorf("expected failed response with error message, got %+v", resp)
	}
}

func TestOrchestrator_ProcessQuery_withEnricher(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	enricher := &MockQueryEnricher{Enriched: "enriched query for LLM"}
	o := NewOrchestrator(base, "", "", nil, enricher)
	resp, err := o.ProcessQuery(context.Background(), &Query{Text: "original"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}
	if resp.Status != "completed" {
		t.Errorf("status: got %s", resp.Status)
	}
	// Delegation uses original query text; enriched is used internally for LLM
	turns := o.GetConversation("default")
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
}

func TestOrchestrator_ProcessQuery_enricherErrorFallsBack(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	enricher := &MockQueryEnricher{Err: errors.New("enrich failed")}
	o := NewOrchestrator(base, "", "", nil, enricher)
	resp, err := o.ProcessQuery(context.Background(), &Query{Text: "hello"})
	if err != nil {
		t.Fatalf("ProcessQuery should not fail on enricher error: %v", err)
	}
	if resp.Status != "completed" {
		t.Errorf("status: got %s", resp.Status)
	}
}

func TestOrchestrator_ProcessQuery_delegation(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	o := NewOrchestrator(base, "http://localhost:9001", "http://localhost:9002", nil, nil)
	if o.DecideDelegation("Find latest AI trends") != "research_agent" {
		t.Error("expected research_agent for Find query")
	}
	if o.DecideDelegation("Calculate sum of data") != "data_agent" {
		t.Error("expected data_agent for Calculate query")
	}
}

func TestOrchestrator_DecideDelegation_allKeywords(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	o := NewOrchestrator(base, "", "", nil, nil)
	tests := []struct {
		query  string
		target string
	}{
		{"research something", "research_agent"},
		{"find x", "research_agent"},
		{"search web", "research_agent"},
		{"web search", "research_agent"},
		{"summarize this", "research_agent"},
		{"data analysis", "data_agent"},
		{"calculate sum", "data_agent"},
		{"query database", "data_agent"},
		{"database lookup", "data_agent"},
		{"compute value", "data_agent"},
		{"hello world", "direct"},
		{"  ", "direct"},
	}
	for _, tt := range tests {
		if got := o.DecideDelegation(tt.query); got != tt.target {
			t.Errorf("DecideDelegation(%q) = %q, want %q", tt.query, got, tt.target)
		}
	}
}

func TestOrchestrator_ConversationState(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	o := NewOrchestrator(base, "", "", nil, nil)
	_, _ = o.ProcessQuery(context.Background(), &Query{Text: "Hello", SessionID: "s1"})
	turns := o.GetConversation("s1")
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	if turns[0].Query != "Hello" {
		t.Errorf("turn query want Hello, got %s", turns[0].Query)
	}
}

func TestOrchestrator_ConversationState_defaultSessionID(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	_ = base.Start()
	defer base.Stop()
	o := NewOrchestrator(base, "", "", nil, nil)
	_, _ = o.ProcessQuery(context.Background(), &Query{Text: "Hi"}) // no SessionID
	turns := o.GetConversation("default")
	if len(turns) != 1 || turns[0].Query != "Hi" {
		t.Errorf("expected one turn with query Hi in session default, got %v", turns)
	}
}

func TestOrchestrator_GetConversation_empty(t *testing.T) {
	base := NewBase("orchestrator", "http://localhost:8080", nil, nil)
	o := NewOrchestrator(base, "", "", nil, nil)
	turns := o.GetConversation("nonexistent")
	if turns != nil {
		t.Errorf("GetConversation(nonexistent) should return nil, got %v", turns)
	}
}

func TestResearchAgent_ProcessQuery_healthCheck(t *testing.T) {
	base := NewBase("research", "http://localhost:9001", DefaultResearchCapabilities, nil)
	_ = base.Start()
	defer base.Stop()
	r := NewResearchAgent(base)
	err := r.Health(context.Background())
	if err != nil {
		t.Errorf("Health when running: %v", err)
	}
	resp, err := r.ProcessQuery(context.Background(), &Query{Text: "test"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}
	if resp.Status != "completed" {
		t.Errorf("status want completed, got %s", resp.Status)
	}
	if resp.Text == "" || resp.Text != "[Research Agent] Skeleton response for: test" {
		t.Errorf("unexpected response text: %q", resp.Text)
	}
}

func TestResearchAgent_ProcessQuery_notRunning(t *testing.T) {
	base := NewBase("research", "http://localhost:9001", DefaultResearchCapabilities, nil)
	r := NewResearchAgent(base)
	resp, err := r.ProcessQuery(context.Background(), &Query{Text: "test"})
	if err == nil {
		t.Fatal("expected error when not running")
	}
	if resp == nil || resp.Status != "failed" {
		t.Errorf("expected failed response, got %+v", resp)
	}
}

func TestDataAgent_HealthCheck(t *testing.T) {
	base := NewBase("data", "http://localhost:9002", DefaultDataCapabilities, nil)
	_ = base.Start()
	defer base.Stop()
	d := NewDataAgent(base)
	if err := d.Health(context.Background()); err != nil {
		t.Errorf("Health: %v", err)
	}
}

func TestDataAgent_ProcessQuery(t *testing.T) {
	base := NewBase("data", "http://localhost:9002", DefaultDataCapabilities, nil)
	_ = base.Start()
	defer base.Stop()
	d := NewDataAgent(base)
	resp, err := d.ProcessQuery(context.Background(), &Query{Text: "get sales data"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}
	if resp.Status != "completed" || resp.Text == "" {
		t.Errorf("resp: %+v", resp)
	}
	if resp.Text != "[Data Agent] Skeleton response for: get sales data" {
		t.Errorf("unexpected text: %q", resp.Text)
	}
}

func TestDataAgent_ProcessQuery_notRunning(t *testing.T) {
	base := NewBase("data", "http://localhost:9002", nil, nil)
	d := NewDataAgent(base)
	resp, err := d.ProcessQuery(context.Background(), &Query{Text: "x"})
	if err == nil {
		t.Fatal("expected error when not running")
	}
	if resp == nil || resp.Status != "failed" {
		t.Errorf("expected failed response, got %+v", resp)
	}
}

func TestUtilityAgent_HealthCheck(t *testing.T) {
	base := NewBase("utility", "http://localhost:9003", DefaultUtilityCapabilities, nil)
	_ = base.Start()
	defer base.Stop()
	u := NewUtilityAgent(base)
	if err := u.Health(context.Background()); err != nil {
		t.Errorf("Health: %v", err)
	}
}

func TestUtilityAgent_ProcessQuery(t *testing.T) {
	base := NewBase("utility", "http://localhost:9003", DefaultUtilityCapabilities, nil)
	_ = base.Start()
	defer base.Stop()
	u := NewUtilityAgent(base)
	resp, err := u.ProcessQuery(context.Background(), &Query{Text: "format json"})
	if err != nil {
		t.Fatalf("ProcessQuery: %v", err)
	}
	if resp.Status != "completed" || resp.Text != "[Utility Agent] Skeleton response for: format json" {
		t.Errorf("resp: %+v", resp)
	}
}

func TestUtilityAgent_ProcessQuery_notRunning(t *testing.T) {
	base := NewBase("utility", "http://localhost:9003", nil, nil)
	u := NewUtilityAgent(base)
	resp, err := u.ProcessQuery(context.Background(), &Query{Text: "x"})
	if err == nil {
		t.Fatal("expected error when not running")
	}
	if resp == nil || resp.Status != "failed" {
		t.Errorf("expected failed response, got %+v", resp)
	}
}

func TestMockLogger(t *testing.T) {
	logger := &MockLogger{}
	logger.Info("a", "k", "v")
	logger.Error("b")
	logger.Debug("c")
	logger.Warn("d")
	if len(logger.InfoCalls) != 1 || logger.InfoCalls[0].Msg != "a" {
		t.Errorf("Info: %+v", logger.InfoCalls)
	}
	if len(logger.ErrCalls) != 1 {
		t.Errorf("Error: %+v", logger.ErrCalls)
	}
}
