package a2a

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidMessage   = errors.New("invalid A2A message")
	ErrInvalidTask      = errors.New("invalid A2A task")
	ErrInvalidPart      = errors.New("invalid A2A part")
	ErrEmptyParts       = errors.New("message must have at least one part")
	ErrEmptyMessageID   = errors.New("messageId is required")
	ErrInvalidRole      = errors.New("role must be 'user' or 'agent'")
	ErrInvalidTaskState = errors.New("invalid task state")
	ErrEmptyTaskID      = errors.New("task id is required")
	ErrEmptyContextID   = errors.New("contextId is required")
)

// ValidateMessage checks that the message has role, at least one part, and messageId.
func ValidateMessage(m *Message) error {
	if m == nil {
		return fmt.Errorf("%w: nil message", ErrInvalidMessage)
	}
	if m.Role != RoleUser && m.Role != RoleAgent {
		return fmt.Errorf("%w: got %q", ErrInvalidRole, m.Role)
	}
	if len(m.Parts) == 0 {
		return ErrEmptyParts
	}
	if m.MessageID == "" {
		return ErrEmptyMessageID
	}
	if m.Kind != "message" {
		m.Kind = "message"
	}
	for i, p := range m.Parts {
		if err := ValidatePart(&p); err != nil {
			return fmt.Errorf("part[%d]: %w", i, err)
		}
	}
	return nil
}

// ValidatePart checks that the part has a valid kind and corresponding content.
func ValidatePart(p *Part) error {
	if p == nil {
		return fmt.Errorf("%w: nil part", ErrInvalidPart)
	}
	switch p.Kind {
	case "text":
		// text part should have non-empty text (recommended)
		return nil
	case "file":
		if p.File == nil {
			return fmt.Errorf("%w: file part missing file", ErrInvalidPart)
		}
		return nil
	case "data":
		if p.Data == nil {
			return fmt.Errorf("%w: data part missing data", ErrInvalidPart)
		}
		return nil
	default:
		return fmt.Errorf("%w: unknown kind %q", ErrInvalidPart, p.Kind)
	}
}

// ValidateTask checks that the task has id, contextId, and status with valid state.
func ValidateTask(t *Task) error {
	if t == nil {
		return fmt.Errorf("%w: nil task", ErrInvalidTask)
	}
	if t.ID == "" {
		return ErrEmptyTaskID
	}
	if t.ContextID == "" {
		return ErrEmptyContextID
	}
	if err := ValidateTaskState(t.Status.State); err != nil {
		return err
	}
	if t.Status.Message != nil {
		if err := ValidateMessage(t.Status.Message); err != nil {
			return fmt.Errorf("status.message: %w", err)
		}
	}
	return nil
}

// ValidateTaskState checks that state is one of the allowed values.
func ValidateTaskState(s TaskState) error {
	switch s {
	case TaskStateSubmitted, TaskStateWorking, TaskStateInputRequired,
		TaskStateCompleted, TaskStateCanceled, TaskStateFailed,
		TaskStateRejected, TaskStateAuthRequired, TaskStateUnknown:
		return nil
	default:
		return fmt.Errorf("%w: %q", ErrInvalidTaskState, s)
	}
}
