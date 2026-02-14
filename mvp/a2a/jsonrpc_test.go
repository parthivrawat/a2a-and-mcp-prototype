package a2a

import (
	"encoding/json"
	"testing"
)

func TestMessageSendRequestRoundTrip(t *testing.T) {
	msg := NewUserMessage("hello")
	params := MessageSendParams{Message: msg}
	req := NewMessageSendRequest("req-1", params)
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded JSONRPCRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.JSONRPC != JSONRPCVersion {
		t.Errorf("jsonrpc want %q got %q", JSONRPCVersion, decoded.JSONRPC)
	}
	if decoded.Method != "message/send" {
		t.Errorf("method want message/send got %q", decoded.Method)
	}
	// Params decoded as generic; for full round-trip use MessageSendParams
	paramsMap, ok := decoded.Params.(map[string]any)
	if !ok {
		t.Fatalf("params not map: %T", decoded.Params)
	}
	msgObj, ok := paramsMap["message"].(map[string]any)
	if !ok {
		t.Fatalf("message not in params or not map")
	}
	if msgObj["role"] != "user" {
		t.Errorf("role want user got %v", msgObj["role"])
	}
}

func TestMessageSendResultDecoded(t *testing.T) {
	raw := `{"jsonrpc":"2.0","id":1,"result":{"task":{"id":"task-1","contextId":"ctx-1","status":{"state":"completed"}}}}`
	var decoded MessageSendResultDecoded
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Result == nil {
		t.Fatal("result is nil")
	}
	if decoded.Result.Task.ID != "task-1" {
		t.Errorf("task id want task-1 got %s", decoded.Result.Task.ID)
	}
	if decoded.Result.Task.Status.State != TaskStateCompleted {
		t.Errorf("state want completed got %s", decoded.Result.Task.Status.State)
	}
}
