package governance

import (
	"context"
	"testing"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

func TestLoggingHooksPreActionReturnsNil(t *testing.T) {
	hooks := NewLoggingHooks()
	event := contractsruntime.GovernanceEvent{
		EventType: "task_result_recorded",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		NodeID:    "node-1",
		Actor:     "node-1",
	}
	if err := hooks.PreAction(context.Background(), event); err != nil {
		t.Fatalf("expected PreAction to return nil, got %v", err)
	}
}

func TestLoggingHooksPostActionReturnsNil(t *testing.T) {
	hooks := NewLoggingHooks()
	event := contractsruntime.GovernanceEvent{
		EventType: "task_result_recorded",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		NodeID:    "node-1",
		Actor:     "node-1",
	}
	if err := hooks.PostAction(context.Background(), event); err != nil {
		t.Fatalf("expected PostAction to return nil, got %v", err)
	}
}

func TestLoggingHooksImplementsHooksInterface(t *testing.T) {
	// Compile-time check that LoggingHooks satisfies the Hooks interface.
	var _ Hooks = NewLoggingHooks()
}
