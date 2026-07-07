package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"mvp/a2a"
)

func TestClient_SendMessage(t *testing.T) {
	// Mock A2A server that echoes a completed task
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("want POST got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("want application/json got %s", r.Header.Get("Content-Type"))
		}
		var req a2a.JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Method != "message/send" {
			http.Error(w, "bad method", http.StatusBadRequest)
			return
		}
		task := a2a.Task{
			ID:        a2a.NewTaskID(),
			ContextID: a2a.NewContextID(),
			Status: a2a.TaskStatus{
				State: a2a.TaskStateCompleted,
				Message: &a2a.Message{
					Role:      a2a.RoleAgent,
					Parts:     []a2a.Part{{Kind: "text", Text: "Echo: done"}},
					MessageID: a2a.NewMessageID(),
					Kind:      "message",
				},
			},
		}
		resp := a2a.MessageSendResultDecoded{
			JSONRPC: a2a.JSONRPCVersion,
			ID:      req.ID,
			Result:  &a2a.MessageSendResult{Task: task},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient()
	task, err := client.SendMessage(context.Background(), server.URL, "hello")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if task.ID == "" {
		t.Error("task ID should be set")
	}
	if task.Status.State != a2a.TaskStateCompleted {
		t.Errorf("state want completed got %s", task.Status.State)
	}
	text, status, _ := TaskToResponse(task)
	if status != "completed" {
		t.Errorf("status want completed got %s", status)
	}
	if text != "Echo: done" {
		t.Errorf("text want Echo: done got %s", text)
	}
}

func TestClient_SendMessage_nonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("server error"))
	}))
	defer server.Close()

	client := NewClient()
	_, err := client.SendMessage(context.Background(), server.URL, "hello")
	if err == nil {
		t.Fatal("expected error for 500")
	}
	if !errors.Is(err, ErrNonOKStatus) {
		t.Errorf("expected ErrNonOKStatus, got %v", err)
	}
}

func TestClient_SendMessageWithParams_RPCError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(a2a.MessageSendResultDecoded{
			JSONRPC: "2.0",
			ID:      "1",
			Error:   &a2a.RPCError{Code: -32600, Message: "Invalid request"},
		})
	}))
	defer server.Close()

	params := a2a.MessageSendParams{Message: a2a.NewUserMessage("hi")}
	req := a2a.NewMessageSendRequest("1", params)
	client := NewClient()
	_, err := client.SendMessageWithParams(context.Background(), server.URL, req)
	if err == nil {
		t.Fatal("expected error for RPC error response")
	}
	if !errors.Is(err, ErrRPCError) {
		t.Errorf("expected ErrRPCError, got %v", err)
	}
}

func TestClient_SendMessageWithParams_noTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(a2a.MessageSendResultDecoded{
			JSONRPC: "2.0",
			ID:      "1",
			Result:  &a2a.MessageSendResult{Task: a2a.Task{}}, // empty task ID
		})
	}))
	defer server.Close()

	params := a2a.MessageSendParams{Message: a2a.NewUserMessage("hi")}
	req := a2a.NewMessageSendRequest("1", params)
	client := NewClient()
	_, err := client.SendMessageWithParams(context.Background(), server.URL, req)
	if err == nil {
		t.Fatal("expected error when result has no task ID")
	}
	if !errors.Is(err, ErrNoTask) {
		t.Errorf("expected ErrNoTask, got %v", err)
	}
}

func TestTaskToResponse_fromArtifacts(t *testing.T) {
	task := a2a.Task{
		ID:        "t1",
		ContextID: "c1",
		Status:    a2a.TaskStatus{State: a2a.TaskStateCompleted},
		Artifacts: []a2a.Artifact{
			{Parts: []a2a.Part{{Kind: "text", Text: "artifact text"}}},
		},
	}
	text, status, errMsg := TaskToResponse(task)
	if text != "artifact text" || status != "completed" || errMsg != "" {
		t.Errorf("TaskToResponse: text=%q status=%q errMsg=%q", text, status, errMsg)
	}
}

func TestTaskToResponse_failedState(t *testing.T) {
	task := a2a.Task{
		ID:     "t1",
		ContextID: "c1",
		Status: a2a.TaskStatus{
			State: a2a.TaskStateFailed,
			Message: &a2a.Message{
				Role: a2a.RoleAgent, Parts: []a2a.Part{{Kind: "text", Text: "failed reason"}},
				MessageID: "m1", Kind: "message",
			},
		},
	}
	text, status, errMsg := TaskToResponse(task)
	if text != "failed reason" || status != "failed" || errMsg != "failed reason" {
		t.Errorf("TaskToResponse: text=%q status=%q errMsg=%q", text, status, errMsg)
	}
}

func TestTaskToResponse_empty(t *testing.T) {
	task := a2a.Task{
		ID:        "t1",
		ContextID: "c1",
		Status:    a2a.TaskStatus{State: a2a.TaskStateWorking},
	}
	text, status, errMsg := TaskToResponse(task)
	if text != "" || status != "working" || errMsg != "" {
		t.Errorf("TaskToResponse: text=%q status=%q errMsg=%q", text, status, errMsg)
	}
}

func TestHTTPHealthChecker_CheckHealth_emptyEndpoint(t *testing.T) {
	h := NewHTTPHealthChecker()
	err := h.CheckHealth(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty endpoint")
	}
}

func TestHTTPHealthChecker_CheckHealth_ok(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	h := NewHTTPHealthChecker()
	err := h.CheckHealth(context.Background(), server.URL)
	if err != nil {
		t.Errorf("CheckHealth: %v", err)
	}
}

func TestNewRequestID(t *testing.T) {
	id1 := NewRequestID()
	id2 := NewRequestID()
	if id1 == "" || id2 == "" {
		t.Error("request IDs should be non-empty")
	}
	if id1 == id2 {
		t.Error("request IDs should be unique")
	}
}

func TestNewClientWithHTTP_nil(t *testing.T) {
	c := NewClientWithHTTP(nil)
	if c.HTTPClient == nil {
		t.Fatal("nil client should be replaced with default")
	}
}
