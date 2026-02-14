package a2a

import (
	"testing"
)

func TestValidateMessage(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if err := ValidateMessage(nil); err == nil {
			t.Fatal("expected error for nil message")
		}
	})
	t.Run("empty role", func(t *testing.T) {
		m := &Message{Role: "invalid", Parts: []Part{{Kind: "text", Text: "x"}}, MessageID: "id"}
		if err := ValidateMessage(m); err == nil {
			t.Fatal("expected error for invalid role")
		}
	})
	t.Run("empty parts", func(t *testing.T) {
		m := &Message{Role: RoleUser, Parts: nil, MessageID: "id"}
		if err := ValidateMessage(m); err == nil {
			t.Fatal("expected error for empty parts")
		}
	})
	t.Run("empty messageId", func(t *testing.T) {
		m := &Message{Role: RoleUser, Parts: []Part{{Kind: "text", Text: "x"}}, MessageID: ""}
		if err := ValidateMessage(m); err == nil {
			t.Fatal("expected error for empty messageId")
		}
	})
	t.Run("valid", func(t *testing.T) {
		m := &Message{Role: RoleUser, Parts: []Part{{Kind: "text", Text: "hello"}}, MessageID: "msg-1", Kind: "message"}
		if err := ValidateMessage(m); err != nil {
			t.Fatalf("expected nil: %v", err)
		}
	})
}

func TestValidateTask(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if err := ValidateTask(nil); err == nil {
			t.Fatal("expected error for nil task")
		}
	})
	t.Run("empty id", func(t *testing.T) {
		task := &Task{ID: "", ContextID: "ctx", Status: TaskStatus{State: TaskStateSubmitted}}
		if err := ValidateTask(task); err == nil {
			t.Fatal("expected error for empty id")
		}
	})
	t.Run("empty contextId", func(t *testing.T) {
		task := &Task{ID: "t1", ContextID: "", Status: TaskStatus{State: TaskStateSubmitted}}
		if err := ValidateTask(task); err == nil {
			t.Fatal("expected error for empty contextId")
		}
	})
	t.Run("valid", func(t *testing.T) {
		task := &Task{ID: "t1", ContextID: "c1", Status: TaskStatus{State: TaskStateCompleted}}
		if err := ValidateTask(task); err != nil {
			t.Fatalf("expected nil: %v", err)
		}
	})
}

func TestValidatePart(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if err := ValidatePart(nil); err == nil {
			t.Fatal("expected error for nil part")
		}
	})
	t.Run("text", func(t *testing.T) {
		p := &Part{Kind: "text", Text: "x"}
		if err := ValidatePart(p); err != nil {
			t.Errorf("text part: %v", err)
		}
	})
	t.Run("file missing file", func(t *testing.T) {
		p := &Part{Kind: "file", File: nil}
		if err := ValidatePart(p); err == nil {
			t.Fatal("expected error for file part without File")
		}
	})
	t.Run("file with file", func(t *testing.T) {
		p := &Part{Kind: "file", File: &FileContent{URI: "https://example.com/f"}}
		if err := ValidatePart(p); err != nil {
			t.Errorf("file part: %v", err)
		}
	})
	t.Run("data missing data", func(t *testing.T) {
		p := &Part{Kind: "data", Data: nil}
		if err := ValidatePart(p); err == nil {
			t.Fatal("expected error for data part without Data")
		}
	})
	t.Run("data with data", func(t *testing.T) {
		p := &Part{Kind: "data", Data: map[string]any{"k": "v"}}
		if err := ValidatePart(p); err != nil {
			t.Errorf("data part: %v", err)
		}
	})
	t.Run("unknown kind", func(t *testing.T) {
		p := &Part{Kind: "unknown"}
		if err := ValidatePart(p); err == nil {
			t.Fatal("expected error for unknown kind")
		}
	})
}

func TestValidateTaskState(t *testing.T) {
	validStates := []TaskState{
		TaskStateSubmitted, TaskStateWorking, TaskStateInputRequired,
		TaskStateCompleted, TaskStateCanceled, TaskStateFailed,
		TaskStateRejected, TaskStateAuthRequired, TaskStateUnknown,
	}
	for _, s := range validStates {
		if err := ValidateTaskState(s); err != nil {
			t.Errorf("ValidateTaskState(%q): %v", s, err)
		}
	}
	if err := ValidateTaskState(TaskState("invalid")); err == nil {
		t.Fatal("expected error for invalid state")
	}
}

func TestValidateTask_withStatusMessage(t *testing.T) {
	invalidMsg := &Message{Role: "user", Parts: nil, MessageID: "x"}
	task := &Task{
		ID:        "t1",
		ContextID: "c1",
		Status:    TaskStatus{State: TaskStateCompleted, Message: invalidMsg},
	}
	if err := ValidateTask(task); err == nil {
		t.Fatal("expected error when status.message is invalid")
	}
	validMsg := &Message{Role: RoleUser, Parts: []Part{{Kind: "text", Text: "ok"}}, MessageID: "m1"}
	task.Status.Message = validMsg
	if err := ValidateTask(task); err != nil {
		t.Errorf("valid status message: %v", err)
	}
}

func TestValidateMessage_setsKind(t *testing.T) {
	m := &Message{Role: RoleUser, Parts: []Part{{Kind: "text", Text: "x"}}, MessageID: "id", Kind: ""}
	if err := ValidateMessage(m); err != nil {
		t.Fatalf("ValidateMessage: %v", err)
	}
	if m.Kind != "message" {
		t.Errorf("ValidateMessage should set Kind to message, got %q", m.Kind)
	}
}

func TestValidateMessage_invalidPart(t *testing.T) {
	m := &Message{
		Role:      RoleUser,
		Parts:     []Part{{Kind: "text", Text: "x"}, {Kind: "unknown"}},
		MessageID: "id",
	}
	if err := ValidateMessage(m); err == nil {
		t.Fatal("expected error for invalid part")
	}
}

func TestNewTaskID_NewMessageID(t *testing.T) {
	id1 := NewTaskID()
	id2 := NewTaskID()
	if id1 == id2 {
		t.Error("task IDs should be unique")
	}
	m1 := NewMessageID()
	m2 := NewMessageID()
	if m1 == m2 {
		t.Error("message IDs should be unique")
	}
}

func TestNewContextID(t *testing.T) {
	c1 := NewContextID()
	c2 := NewContextID()
	if c1 == c2 {
		t.Error("context IDs should be unique")
	}
	if c1 == "" {
		t.Error("context ID should be non-empty")
	}
}
