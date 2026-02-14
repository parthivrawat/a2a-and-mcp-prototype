package a2a

// NewUserMessage creates a user message with a single text part and new messageId.
func NewUserMessage(text string) Message {
	return Message{
		Role:      RoleUser,
		Parts:     []Part{{Kind: "text", Text: text}},
		MessageID: NewMessageID(),
		Kind:      "message",
	}
}

// NewUserMessageWithID creates a user message with the given messageId (e.g. for idempotency).
func NewUserMessageWithID(text, messageID string) Message {
	return Message{
		Role:      RoleUser,
		Parts:     []Part{{Kind: "text", Text: text}},
		MessageID: messageID,
		Kind:      "message",
	}
}

// NewAgentMessage creates an agent message with a single text part.
func NewAgentMessage(text, messageID string) Message {
	return Message{
		Role:      RoleAgent,
		Parts:     []Part{{Kind: "text", Text: text}},
		MessageID: messageID,
		Kind:      "message",
	}
}
