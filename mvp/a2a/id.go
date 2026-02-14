package a2a

import (
	"github.com/google/uuid"
)

// NewTaskID returns a new unique task ID (UUID v4).
func NewTaskID() string {
	return uuid.New().String()
}

// NewMessageID returns a new unique message ID (UUID v4).
func NewMessageID() string {
	return uuid.New().String()
}

// NewContextID returns a new unique context ID (UUID v4).
func NewContextID() string {
	return uuid.New().String()
}
