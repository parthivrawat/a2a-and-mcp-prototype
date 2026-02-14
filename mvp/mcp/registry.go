package mcp

import (
	"sync"
)

// Registry holds tools for discovery and invocation.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds or replaces a tool by name. Name is taken from tool.Metadata().Name.
func (r *Registry) Register(t Tool) {
	if t == nil {
		return
	}
	meta := t.Metadata()
	name := meta.Name
	if name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[name] = t
}

// Unregister removes a tool by name.
func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tools, name)
}

// Get returns the tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	return t, ok
}

// List returns definitions of all registered tools (for discovery).
func (r *Registry) List() []ToolDef {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ToolDef, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t.Metadata())
	}
	return out
}

// ListWithCursor supports pagination: pass cursor (e.g. tool name) and limit; returns nextCursor if more.
func (r *Registry) ListWithCursor(cursor string, limit int) ([]ToolDef, string) {
	if limit <= 0 {
		limit = 100
	}
	r.mu.RLock()
	names := make([]string, 0, len(r.tools))
	for n := range r.tools {
		names = append(names, n)
	}
	r.mu.RUnlock()
	// simple ordering by name; cursor is last seen name
	// sort for stable pagination
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	start := 0
	for i, n := range names {
		if n == cursor {
			start = i + 1
			break
		}
	}
	end := start + limit
	if end > len(names) {
		end = len(names)
	}
	page := names[start:end]
	r.mu.RLock()
	out := make([]ToolDef, 0, len(page))
	for _, n := range page {
		if t, ok := r.tools[n]; ok {
			out = append(out, t.Metadata())
		}
	}
	r.mu.RUnlock()
	var nextCursor string
	if end < len(names) {
		nextCursor = names[end-1]
	}
	return out, nextCursor
}
