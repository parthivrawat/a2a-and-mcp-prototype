// Package transport implements HTTP-based A2A communication.

package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"mvp/a2a"
)

var (
	ErrNonOKStatus = errors.New("HTTP response status is not OK")
	ErrRPCError    = errors.New("JSON-RPC error response")
	ErrNoTask      = errors.New("response has no task")
)

// Client is an HTTP client for A2A agent communication.
type Client struct {
	HTTPClient *http.Client
}

// NewClient returns an A2A HTTP client with default timeout (30s).
func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// NewClientWithHTTP allows injecting a custom *http.Client.
func NewClientWithHTTP(c *http.Client) *Client {
	if c == nil {
		c = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{HTTPClient: c}
}

// SendMessage sends an A2A message/send request to the given endpoint and returns the Task.
// The endpoint should be the agent's A2A base URL (e.g. https://agent.example.com/a2a).
func (c *Client) SendMessage(ctx context.Context, endpoint, text string) (a2a.Task, error) {
	msg := a2a.NewUserMessage(text)
	if err := a2a.ValidateMessage(&msg); err != nil {
		return a2a.Task{}, fmt.Errorf("validate message: %w", err)
	}
	params := a2a.MessageSendParams{Message: msg}
	req := a2a.NewMessageSendRequest(NewRequestID(), params)
	return c.SendMessageWithParams(ctx, endpoint, req)
}

// SendMessageWithParams sends the given message/send JSON-RPC request to endpoint and returns the Task.
func (c *Client) SendMessageWithParams(ctx context.Context, endpoint string, req a2a.JSONRPCRequest) (a2a.Task, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return a2a.Task{}, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return a2a.Task{}, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return a2a.Task{}, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return a2a.Task{}, fmt.Errorf("%w: status=%d body=%s", ErrNonOKStatus, resp.StatusCode, string(bodyBytes))
	}

	var decoded a2a.MessageSendResultDecoded
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return a2a.Task{}, fmt.Errorf("decode response: %w", err)
	}
	if decoded.Error != nil {
		return a2a.Task{}, fmt.Errorf("%w: code=%d message=%s", ErrRPCError, decoded.Error.Code, decoded.Error.Message)
	}
	if decoded.Result == nil || decoded.Result.Task.ID == "" {
		return a2a.Task{}, ErrNoTask
	}
	return decoded.Result.Task, nil
}

// RequestID generates a simple request id for JSON-RPC (can be replaced with UUID).
func NewRequestID() string {
	return a2a.NewMessageID()
}

// HTTPHealthChecker checks agent health via HTTP GET. It tries /.well-known/agent.json first (A2A),
// then /health. Returns nil if any returns 200.
type HTTPHealthChecker struct {
	Client *http.Client
}

// NewHTTPHealthChecker returns a health checker with default 5s timeout.
func NewHTTPHealthChecker() *HTTPHealthChecker {
	return &HTTPHealthChecker{
		Client: &http.Client{Timeout: 5 * time.Second},
	}
}

// CheckHealth implements registry.HealthChecker. GET baseURL/.well-known/agent.json or baseURL/health.
func (h *HTTPHealthChecker) CheckHealth(ctx context.Context, baseURL string) error {
	if baseURL == "" {
		return fmt.Errorf("empty endpoint")
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	urls := []string{baseURL + "/.well-known/agent.json", baseURL + "/health", baseURL}
	for _, u := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return nil
		}
	}
	return fmt.Errorf("health check failed for %s", baseURL)
}

// TaskToResponse converts an A2A Task to a simple text status and error message.
// It uses the first text part from the status message or artifacts, and maps TaskState to status string.
func TaskToResponse(task a2a.Task) (text, status, errMsg string) {
	status = string(task.Status.State)
	if task.Status.Message != nil {
		for _, p := range task.Status.Message.Parts {
			if p.Kind == "text" && p.Text != "" {
				text = p.Text
				break
			}
		}
	}
	if text == "" && len(task.Artifacts) > 0 {
		for _, a := range task.Artifacts {
			for _, p := range a.Parts {
				if p.Kind == "text" && p.Text != "" {
					text = p.Text
					return text, status, ""
				}
			}
		}
	}
	if task.Status.State == a2a.TaskStateFailed || task.Status.State == a2a.TaskStateRejected {
		errMsg = text
	}
	return text, status, errMsg
}
