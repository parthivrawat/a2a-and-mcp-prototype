package registry

import (
	"context"
	"sync"
	"time"
)

// AgentInfo describes a registered agent for discovery.
type AgentInfo struct {
	ID           string
	Name         string
	Endpoint     string   // A2A base URL (e.g. https://agent.example.com/a2a)
	Capabilities []string
	RegisteredAt time.Time
}

// HealthChecker is used to verify an agent is reachable.
type HealthChecker interface {
	CheckHealth(ctx context.Context, endpoint string) error
}

// Registry stores agents and supports capability-based lookup.
type Registry struct {
	mu        sync.RWMutex
	byID      map[string]*AgentInfo
	byCap     map[string]map[string]struct{} // capability -> set of agent IDs
	health    HealthChecker
}

// New creates an in-memory agent registry. health may be nil (health checks skipped).
func New(health HealthChecker) *Registry {
	return &Registry{
		byID:  make(map[string]*AgentInfo),
		byCap: make(map[string]map[string]struct{}),
		health: health,
	}
}

// Register adds or updates an agent. If ID is empty, Name is used as ID.
func (r *Registry) Register(info AgentInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if info.ID == "" {
		info.ID = info.Name
	}
	if info.RegisteredAt.IsZero() {
		info.RegisteredAt = time.Now().UTC()
	}
	// Remove old capability index for this ID
	if old, exists := r.byID[info.ID]; exists {
		for _, c := range old.Capabilities {
			if m := r.byCap[c]; m != nil {
				delete(m, info.ID)
			}
		}
	}
	r.byID[info.ID] = &info
	for _, c := range info.Capabilities {
		if r.byCap[c] == nil {
			r.byCap[c] = make(map[string]struct{})
		}
		r.byCap[c][info.ID] = struct{}{}
	}
}

// Unregister removes an agent by ID.
func (r *Registry) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	info, ok := r.byID[id]
	if !ok {
		return
	}
	delete(r.byID, id)
	for _, c := range info.Capabilities {
		if m := r.byCap[c]; m != nil {
			delete(m, id)
		}
	}
}

// Get returns the agent by ID.
func (r *Registry) Get(id string) (AgentInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.byID[id]
	if !ok || a == nil {
		return AgentInfo{}, false
	}
	return *a, true
}

// FindByCapability returns all agents that declare the given capability.
func (r *Registry) FindByCapability(capability string) []AgentInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids, ok := r.byCap[capability]
	if !ok || len(ids) == 0 {
		return nil
	}
	out := make([]AgentInfo, 0, len(ids))
	for id := range ids {
		if a, ok := r.byID[id]; ok && a != nil {
			out = append(out, *a)
		}
	}
	return out
}

// List returns all registered agents.
func (r *Registry) List() []AgentInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]AgentInfo, 0, len(r.byID))
	for _, a := range r.byID {
		if a != nil {
			out = append(out, *a)
		}
	}
	return out
}

// CheckHealth runs the registry's health checker for the agent's endpoint.
// If no HealthChecker was set, returns nil (no check).
func (r *Registry) CheckHealth(ctx context.Context, agentID string) error {
	r.mu.RLock()
	a, ok := r.byID[agentID]
	checker := r.health
	r.mu.RUnlock()
	if !ok || a == nil || checker == nil {
		return nil
	}
	return checker.CheckHealth(ctx, a.Endpoint)
}

// SetHealthChecker sets the health checker used by CheckHealth.
func (r *Registry) SetHealthChecker(h HealthChecker) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.health = h
}
