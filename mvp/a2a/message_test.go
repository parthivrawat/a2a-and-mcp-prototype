package a2a

import (
	"testing"
)

func TestNewUserMessage(t *testing.T) {
	msg := NewUserMessage("hello")
	if msg.Role != RoleUser {
		t.Errorf("Role: got %q want user", msg.Role)
	}
	if msg.Kind != "message" {
		t.Errorf("Kind: got %q want message", msg.Kind)
	}
	if msg.MessageID == "" {
		t.Error("MessageID should be set")
	}
	if len(msg.Parts) != 1 || msg.Parts[0].Kind != "text" || msg.Parts[0].Text != "hello" {
		t.Errorf("Parts: got %+v", msg.Parts)
	}
}

func TestNewUserMessageWithID(t *testing.T) {
	msg := NewUserMessageWithID("hi", "msg-123")
	if msg.Role != RoleUser {
		t.Errorf("Role: got %q", msg.Role)
	}
	if msg.MessageID != "msg-123" {
		t.Errorf("MessageID: got %q want msg-123", msg.MessageID)
	}
	if len(msg.Parts) != 1 || msg.Parts[0].Text != "hi" {
		t.Errorf("Parts: %+v", msg.Parts)
	}
}

func TestNewAgentMessage(t *testing.T) {
	msg := NewAgentMessage("reply", "mid-1")
	if msg.Role != RoleAgent {
		t.Errorf("Role: got %q want agent", msg.Role)
	}
	if msg.MessageID != "mid-1" {
		t.Errorf("MessageID: got %q", msg.MessageID)
	}
	if len(msg.Parts) != 1 || msg.Parts[0].Text != "reply" {
		t.Errorf("Parts: %+v", msg.Parts)
	}
}

func TestNewUserMessage_uniqueIDs(t *testing.T) {
	m1 := NewUserMessage("a")
	m2 := NewUserMessage("b")
	if m1.MessageID == m2.MessageID {
		t.Error("NewUserMessage should generate unique message IDs")
	}
}
