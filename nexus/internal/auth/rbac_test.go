package auth

import "testing"

func TestCan(t *testing.T) {
	tests := []struct {
		role Role
		perm Permission
		want bool
	}{
		{RoleAdmin, PermWorkspaceCreate, true},
		{RoleAdmin, PermJobExecute, true},
		{RoleAgent, PermJobExecute, true},
		{RoleAgent, PermWorkspaceCreate, false}, // agent cannot create workspaces
		{RoleViewer, PermJobExecute, false},     // viewer is read-only
		{RoleViewer, PermLogsRead, true},
		{Role("nonexistent"), PermLogsRead, false}, // unknown role fails closed
	}

	for _, tt := range tests {
		got := Can(tt.role, tt.perm)
		if got != tt.want {
			t.Errorf("Can(%q, %q) = %v, want %v", tt.role, tt.perm, got, tt.want)
		}
	}
}

func TestRequire(t *testing.T) {
	if err := Require(RoleAdmin, PermWorkspaceCreate); err != nil {
		t.Errorf("expected admin to have PermWorkspaceCreate, got error: %v", err)
	}

	if err := Require(RoleViewer, PermJobExecute); err == nil {
		t.Error("expected viewer to lack PermJobExecute, got no error")
	}
}