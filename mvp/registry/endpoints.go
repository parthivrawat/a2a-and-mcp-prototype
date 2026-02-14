package registry

import (
	"encoding/json"
	"net/http"
)

// Handler returns an http.Handler that serves agent registration and discovery.
// Routes:
//   - POST /register — register an agent (JSON body: AgentInfo, id/name/endpoint/capabilities)
//   - GET /agents?capability=web_search — list agents with given capability
//   - GET /agents — list all agents
//   - GET /agents/{id} — get agent by ID
//   - DELETE /agents/{id} — unregister agent
//   - GET /agents/{id}/health — run health check for agent (uses registry's HealthChecker)
func (r *Registry) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", r.handleRegister)
	mux.HandleFunc("GET /agents", r.handleListOrFind)
	mux.HandleFunc("GET /agents/{id}", r.handleGet)
	mux.HandleFunc("DELETE /agents/{id}", r.handleUnregister)
	mux.HandleFunc("GET /agents/{id}/health", r.handleHealth)
	return mux
}

func (r *Registry) handleRegister(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var info AgentInfo
	if err := json.NewDecoder(req.Body).Decode(&info); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	if info.Name == "" || info.Endpoint == "" {
		http.Error(w, "name and endpoint are required", http.StatusBadRequest)
		return
	}
	r.Register(info)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(info)
}

func (r *Registry) handleListOrFind(w http.ResponseWriter, req *http.Request) {
	capability := req.URL.Query().Get("capability")
	var list []AgentInfo
	if capability != "" {
		list = r.FindByCapability(capability)
	} else {
		list = r.List()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func (r *Registry) handleGet(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	info, ok := r.Get(id)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(info)
}

func (r *Registry) handleUnregister(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	r.Unregister(id)
	w.WriteHeader(http.StatusNoContent)
}

func (r *Registry) handleHealth(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	err := r.CheckHealth(req.Context(), id)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "unhealthy", "error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}
