package a2a

// TaskState represents the lifecycle state of an A2A task.
type TaskState string

const (
	TaskStateSubmitted     TaskState = "submitted"
	TaskStateWorking       TaskState = "working"
	TaskStateInputRequired TaskState = "input-required"
	TaskStateCompleted     TaskState = "completed"
	TaskStateCanceled      TaskState = "canceled"
	TaskStateFailed        TaskState = "failed"
	TaskStateRejected      TaskState = "rejected"
	TaskStateAuthRequired  TaskState = "auth-required"
	TaskStateUnknown       TaskState = "unknown"
)

// IsTerminal returns true if the task state is terminal (no further updates expected).
func (s TaskState) IsTerminal() bool {
	switch s {
	case TaskStateCompleted, TaskStateCanceled, TaskStateFailed, TaskStateRejected, TaskStateUnknown:
		return true
	default:
		return false
	}
}

// MessageRole is "user" or "agent".
type MessageRole string

const (
	RoleUser  MessageRole = "user"
	RoleAgent MessageRole = "agent"
)

// TextPart represents plain text content in a message.
type TextPart struct {
	Kind     string            `json:"kind"` // "text"
	Text     string            `json:"text"`
	Metadata map[string]any    `json:"metadata,omitempty"`
}

// FilePart represents file-based content (reference or inline).
type FilePart struct {
	Kind     string            `json:"kind"` // "file"
	File     FileContent       `json:"file"`
	Metadata map[string]any    `json:"metadata,omitempty"`
}

// FileContent holds either URI or inline bytes.
type FileContent struct {
	URI         string `json:"uri,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	// InlineBytes can be base64-encoded when using bytes
	InlineBytes string `json:"inlineBytes,omitempty"`
}

// DataPart represents structured data (e.g. JSON).
type DataPart struct {
	Kind     string         `json:"kind"` // "data"
	Data     map[string]any `json:"data"`
	MimeType string         `json:"mimeType,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// Message represents a single communication turn (user or agent).
type Message struct {
	Role             MessageRole     `json:"role"`
	Parts            []Part          `json:"parts"`
	MessageID        string          `json:"messageId"`
	TaskID           string          `json:"taskId,omitempty"`
	ContextID        string          `json:"contextId,omitempty"`
	Kind             string          `json:"kind"` // "message"
	Metadata         map[string]any  `json:"metadata,omitempty"`
	ReferenceTaskIDs []string        `json:"referenceTaskIds,omitempty"`
}

// Part is a union of TextPart, FilePart, DataPart. We use a single struct with optional fields
// for JSON round-trip; kind discriminator selects which fields apply.
type Part struct {
	Kind         string         `json:"kind"`
	Text         string         `json:"text,omitempty"`
	File         *FileContent   `json:"file,omitempty"`
	Data         map[string]any `json:"data,omitempty"`
	MimeType     string         `json:"mimeType,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// TaskStatus holds current state and optional message/timestamp.
type TaskStatus struct {
	State     TaskState `json:"state"`
	Message   *Message  `json:"message,omitempty"`
	Timestamp string    `json:"timestamp,omitempty"` // ISO 8601
}

// Task is the A2A unit of work.
type Task struct {
	ID        string      `json:"id"`
	ContextID string      `json:"contextId"`
	Status    TaskStatus  `json:"status"`
	Artifacts []Artifact  `json:"artifacts,omitempty"`
	History   []Message   `json:"history,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Artifact is an output (e.g. document, image) from the agent.
type Artifact struct {
	ArtifactID string  `json:"artifactId"`
	Parts      []Part  `json:"parts"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}
