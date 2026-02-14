package mcp

import (
	"testing"
)

func TestValidateRequiredString_full(t *testing.T) {
	args := map[string]any{"a": "ok", "b": 42}
	v, err := ValidateRequiredString(args, "a")
	if err != nil || v != "ok" {
		t.Errorf("a: v=%q err=%v", v, err)
	}
	_, err = ValidateRequiredString(args, "missing")
	if err == nil {
		t.Error("expected error for missing")
	}
	_, err = ValidateRequiredString(args, "b")
	if err == nil {
		t.Error("expected error for non-string")
	}
}

func TestValidateRequiredString_emptyString(t *testing.T) {
	args := map[string]any{"key": ""}
	v, err := ValidateRequiredString(args, "key")
	if err != nil {
		t.Errorf("empty string is still valid: %v", err)
	}
	if v != "" {
		t.Errorf("v: got %q", v)
	}
}

func TestOptionalString(t *testing.T) {
	args := map[string]any{"name": "alice", "num": 42}
	if got := OptionalString(args, "name", "default"); got != "alice" {
		t.Errorf("OptionalString name: got %q", got)
	}
	if got := OptionalString(args, "missing", "default"); got != "default" {
		t.Errorf("OptionalString missing: got %q", got)
	}
	if got := OptionalString(args, "num", "default"); got != "default" {
		t.Errorf("OptionalString non-string: got %q", got)
	}
}

func TestOptionalInt_full(t *testing.T) {
	args := map[string]any{"n": float64(10)}
	if got := OptionalInt(args, "n", 0); got != 10 {
		t.Errorf("OptionalInt: got %d", got)
	}
	if got := OptionalInt(args, "missing", 5); got != 5 {
		t.Errorf("OptionalInt default: got %d", got)
	}
}

func TestOptionalInt_intType(t *testing.T) {
	args := map[string]any{"n": 7}
	if got := OptionalInt(args, "n", 0); got != 7 {
		t.Errorf("OptionalInt int: got %d", got)
	}
}

func TestOptionalInt_invalidType(t *testing.T) {
	args := map[string]any{"n": "not a number"}
	if got := OptionalInt(args, "n", 99); got != 99 {
		t.Errorf("OptionalInt invalid type: got %d want 99", got)
	}
}
