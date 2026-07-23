package tui

import (
	"testing"
)

func TestEnqueueCommand(t *testing.T) {
	m := Model{chainCommands: []string{"a"}}
	m.enqueueCommand("b")
	m.enqueueCommand("c")
	if got, want := m.chainCommands, []string{"a", "b", "c"}; !eqStr(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// TestEnqueueCommandKeepsQuitLast guards the queue bug where pressing q mid-run
// left the quit sentinel in the slice; a command enqueued afterwards landed
// *behind* it and was silently dropped by advanceChain, even though the sidebar
// rendered quit last. New steps must be inserted before a trailing sentinel.
func TestEnqueueCommandKeepsQuitLast(t *testing.T) {
	m := Model{chainCommands: []string{"a", quitSentinel}}
	m.enqueueCommand("b")
	if got, want := m.chainCommands, []string{"a", "b", quitSentinel}; !eqStr(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	m.enqueueCommand("c")
	if got, want := m.chainCommands, []string{"a", "b", "c", quitSentinel}; !eqStr(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func eqStr(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
