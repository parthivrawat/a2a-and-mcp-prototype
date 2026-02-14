// Package mcp: SSE (Server-Sent Events) for real-time streaming to clients.
package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Stream event type constants for agent/MCP operations.
const (
	EventReasoning  = "reasoning"
	EventAgentCall  = "agent_call"
	EventToolCall   = "tool_call"
	EventResult     = "result"
	EventConnection = "connection"
	EventError      = "error"
)

// StreamEvent is a single event sent over SSE. Type identifies the kind; Data is JSON payload.
type StreamEvent struct {
	Type      string         `json:"type"`
	Data      map[string]any `json:"data,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
	ID        string         `json:"id,omitempty"`
}

// EventEmitter is implemented by Hub so agents can emit events without depending on HTTP.
type EventEmitter interface {
	Emit(event StreamEvent)
}

// Client represents one SSE subscriber. Events are sent on the send channel.
type Client struct {
	id     string
	send   chan StreamEvent
	done   chan struct{}
	closed bool
	mu     sync.Mutex
}

// Hub manages SSE client connections and broadcasts events to all connected clients.
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
	nextID  int
}

// NewHub creates a new SSE hub for broadcasting events.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]struct{}),
	}
}

// Emit implements EventEmitter: broadcast the event to all connected clients.
func (h *Hub) Emit(event StreamEvent) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	h.Broadcast(event)
}

// Broadcast sends the event to every connected client. Drops event if client buffer is full.
func (h *Hub) Broadcast(event StreamEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		c.sendOrDrop(event)
	}
}

func (c *Client) sendOrDrop(event StreamEvent) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	select {
	case c.send <- event:
	default:
		// Channel full; drop to avoid blocking broadcaster
	}
}

// Register adds a new client and returns it. Caller must call Unregister when done.
func (h *Hub) Register() *Client {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.nextID++
	id := fmt.Sprintf("client-%d", h.nextID)
	c := &Client{
		id:   id,
		send: make(chan StreamEvent, 64),
		done: make(chan struct{}),
	}
	h.clients[c] = struct{}{}
	return c
}

// Unregister removes the client and signals it to stop. The client's send channel
// is not closed to avoid panic if Broadcast is still sending; the handler exits on done.
func (h *Hub) Unregister(c *Client) {
	if c == nil {
		return
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	close(c.done)
	c.mu.Unlock()

	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

// ClientCount returns the number of connected clients (for tests/monitoring).
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// HandleSSE handles GET requests for the SSE stream. Blocks until client disconnects.
func (h *Hub) HandleSSE(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	client := h.Register()
	defer h.Unregister(client)

	// Send connection confirmation
	_ = writeSSEEvent(w, StreamEvent{
		Type:      EventConnection,
		Data:      map[string]any{"message": "connected", "client_id": client.id},
		Timestamp: time.Now().UTC(),
		ID:        client.id,
	})
	flusher.Flush()

	for {
		select {
		case event, ok := <-client.send:
			if !ok {
				return
			}
			if err := writeSSEEvent(w, event); err != nil {
				log.Printf("sse write error: %v", err)
				return
			}
			flusher.Flush()
		case <-client.done:
			return
		case <-req.Context().Done():
			return
		}
	}
}

// writeSSEEvent writes one event in SSE format: "data: {json}\n\n".
func writeSSEEvent(w http.ResponseWriter, event StreamEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}
