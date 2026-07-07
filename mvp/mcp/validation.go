package mcp

import (
	"fmt"
)

// ValidateRequiredString checks that key is present in arguments and is a non-empty string.
func ValidateRequiredString(arguments map[string]any, key string) (string, error) {
	v, ok := arguments[key]
	if !ok {
		return "", fmt.Errorf("missing required argument: %s", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("argument %s must be a string", key)
	}
	return s, nil
}

// OptionalString returns the string value for key, or defaultVal if missing/invalid.
func OptionalString(arguments map[string]any, key, defaultVal string) string {
	v, ok := arguments[key]
	if !ok {
		return defaultVal
	}
	s, ok := v.(string)
	if !ok {
		return defaultVal
	}
	return s
}

// OptionalInt returns the int value for key (float64 from JSON), or defaultVal if missing/invalid.
func OptionalInt(arguments map[string]any, key string, defaultVal int) int {
	v, ok := arguments[key]
	if !ok {
		return defaultVal
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return defaultVal
	}
}

// ErrorContent creates a ContentItem representing an error message.
func ErrorContent(message string) []ContentItem {
	return []ContentItem{{Type: "text", Text: message}}
}

// ClampInt clamps value between min and max inclusive.
func ClampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
