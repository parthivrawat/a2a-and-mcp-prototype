package registry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegistry_Register_FindByCapability(t *testing.T) {
	r := New(nil)
	r.Register(AgentInfo{
		Name:         "research",
		Endpoint:     "http://localhost:9001",
		Capabilities: []string{"web_search", "summarization"},
	})
	r.Register(AgentInfo{
		Name:         "data",
		Endpoint:     "http://localhost:9002",
		Capabilities: []string{"database_query", "computation"},
	})

	list := r.FindByCapability("web_search")
	if len(list) != 1 {
		t.Fatalf("FindByCapability(web_search) want 1 got %d", len(list))
	}
	if list[0].Name != "research" {
		t.Errorf("want research got %s", list[0].Name)
	}

	list = r.FindByCapability("database_query")
	if len(list) != 1 {
		t.Fatalf("FindByCapability(database_query) want 1 got %d", len(list))
	}

	all := r.List()
	if len(all) != 2 {
		t.Fatalf("List want 2 got %d", len(all))
	}
}

func TestRegistry_Unregister(t *testing.T) {
	r := New(nil)
	r.Register(AgentInfo{ID: "a1", Name: "a1", Endpoint: "http://e1", Capabilities: []string{"cap1"}})
	r.Unregister("a1")
	_, ok := r.Get("a1")
	if ok {
		t.Fatal("Get(a1) should be false after Unregister")
	}
	if len(r.FindByCapability("cap1")) != 0 {
		t.Error("FindByCapability should return 0 after Unregister")
	}
}

func TestRegistry_Endpoints(t *testing.T) {
	r := New(nil)
	h := r.Handler()

	// POST /register
	body := `{"name":"test","endpoint":"http://localhost:9999","capabilities":["c1"]}`
	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("POST /register want 201 got %d", rec.Code)
	}

	// GET /agents?capability=c1
	req = httptest.NewRequest(http.MethodGet, "/agents?capability=c1", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /agents?capability=c1 want 200 got %d", rec.Code)
	}
}
