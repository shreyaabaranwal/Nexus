package workspace

import "testing"

func TestTransition_ValidPaths(t *testing.T) {
	tests := []struct {
		from, to State
	}{
		{StateCreated, StateRunning},
		{StateCreated, StateDeleted},
		{StateRunning, StateStopped},
		{StateRunning, StateDeleted},
		{StateStopped, StateRunning},
		{StateStopped, StateDeleted},
	}

	for _, tt := range tests {
		s := &Session{State: tt.from}
		if err := s.Transition(tt.to); err != nil {
			t.Errorf("expected %s -> %s to be valid, got error: %v", tt.from, tt.to, err)
		}
		if s.State != tt.to {
			t.Errorf("expected state to be %s after transition, got %s", tt.to, s.State)
		}
	}
}

func TestTransition_InvalidPaths(t *testing.T) {
	tests := []struct {
		from, to State
	}{
		{StateDeleted, StateRunning}, // terminal state, no way out
		{StateCreated, StateStopped}, // must go through Running first
	}

	for _, tt := range tests {
		s := &Session{State: tt.from}
		if err := s.Transition(tt.to); err == nil {
			t.Errorf("expected %s -> %s to be rejected, but it succeeded", tt.from, tt.to)
		}
	}
}

func TestIsTerminal(t *testing.T) {
	if (&Session{State: StateDeleted}).IsTerminal() != true {
		t.Error("DELETED should be terminal")
	}
	if (&Session{State: StateCreated}).IsTerminal() != false {
		t.Error("CREATED should not be terminal")
	}
}