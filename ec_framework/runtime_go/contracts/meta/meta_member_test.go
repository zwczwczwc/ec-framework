package meta_test

import (
	"testing"

	"ec-framework/ec_framework/runtime_go/contracts/meta"
)

func TestMetaMemberRoleConstants(t *testing.T) {
	if meta.RoleWatchdog != "watchdog" {
		t.Errorf("expected watchdog, got %s", meta.RoleWatchdog)
	}
	if meta.RoleCurator != "curator" {
		t.Errorf("expected curator, got %s", meta.RoleCurator)
	}
	if meta.RoleArchitect != "architect" {
		t.Errorf("expected architect, got %s", meta.RoleArchitect)
	}
}

func TestIsValidMetaMemberRole(t *testing.T) {
	tests := []struct {
		role    string
		isValid bool
	}{
		{string(meta.RoleWatchdog), true},
		{string(meta.RoleCurator), true},
		{string(meta.RoleArchitect), true},
		{"unknown", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := meta.IsValidRole(tt.role); got != tt.isValid {
			t.Errorf("IsValidRole(%q) = %v, want %v", tt.role, got, tt.isValid)
		}
	}
}
