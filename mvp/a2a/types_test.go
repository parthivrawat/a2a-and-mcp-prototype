package a2a

import (
	"testing"
)

func TestTaskState_IsTerminal(t *testing.T) {
	terminal := []TaskState{
		TaskStateCompleted, TaskStateCanceled, TaskStateFailed,
		TaskStateRejected, TaskStateUnknown,
	}
	for _, s := range terminal {
		if !s.IsTerminal() {
			t.Errorf("%q should be terminal", s)
		}
	}
	nonTerminal := []TaskState{
		TaskStateSubmitted, TaskStateWorking, TaskStateInputRequired, TaskStateAuthRequired,
	}
	for _, s := range nonTerminal {
		if s.IsTerminal() {
			t.Errorf("%q should not be terminal", s)
		}
	}
	if (TaskState("other")).IsTerminal() {
		t.Error("unknown state should not be terminal")
	}
}
