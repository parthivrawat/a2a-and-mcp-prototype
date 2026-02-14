// Example SSE client for MCP agent events. Connects to GET /mcp/events,
// parses and displays events, with connection error handling and reconnection logic.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

	const (
		defaultBaseURL  = "http://localhost:8080"
		initialBackoff  = 500 * time.Millisecond
		maxBackoff      = 30 * time.Second
	)

func main() {
	base := flag.String("url", defaultBaseURL, "Base URL of MCP server (e.g. http://localhost:8080)")
	flag.Parse()

	url := strings.TrimSuffix(*base, "/") + "/mcp/events"
	client := &SSEClient{
		URL:     url,
		OnEvent: displayEvent,
		OnError: func(err error) { log.Printf("[error] %v", err) },
	}

	log.Printf("Connecting to %s (reconnect with backoff on disconnect)", url)
	for attempt := 0; ; attempt++ {
		err := client.Connect()
		if err != nil {
			client.OnError(err)
		}
		backoff := initialBackoff
		for i := 0; i < attempt && i < 8; i++ {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
				break
			}
		}
		log.Printf("Reconnecting in %v (attempt %d)", backoff, attempt+1)
		time.Sleep(backoff)
	}
}

// SSEClient connects to an SSE endpoint, parses events, and optionally reconnects.
type SSEClient struct {
	URL     string
	OnEvent func(Event)
	OnError func(error)
}

// Event is the parsed SSE event payload (matches mcp.StreamEvent).
type Event struct {
	Type      string         `json:"type"`
	Data      map[string]any `json:"data,omitempty"`
	Timestamp string         `json:"timestamp"`
	ID        string         `json:"id,omitempty"`
}

// Connect runs one connection loop. Returns when the connection drops or context is done.
func (c *SSEClient) Connect() error {
	req, err := http.NewRequest(http.MethodGet, c.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")

	client := &http.Client{Timeout: 0}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}

	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		if payload == "" {
			continue
		}
		var ev Event
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			if c.OnError != nil {
				c.OnError(fmt.Errorf("parse event: %w", err))
			}
			continue
		}
		if c.OnEvent != nil {
			c.OnEvent(ev)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("read: %w", err)
	}
	return nil
}

func displayEvent(ev Event) {
	ts := ev.Timestamp
	if len(ts) > 25 {
		ts = ts[:25]
	}
	fmt.Printf("[%s] %s", ts, ev.Type)
	if ev.ID != "" {
		fmt.Printf(" id=%s", ev.ID)
	}
	fmt.Println()
	for k, v := range ev.Data {
		fmt.Printf("  %s: %v\n", k, v)
	}
	if len(ev.Data) > 0 {
		fmt.Println()
	}
}
