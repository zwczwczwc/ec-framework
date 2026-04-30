package runtime

import "testing"

func TestRuntimeTaskSeparatesCoordinationAndExecutionOwnership(t *testing.T) {
	task := RuntimeTask{
		TaskID:                   "task-1",
		CoordinationOwnerNodeID:  "hermes-node",
		CoordinationOwnerAgentID: "hermes-default",
		ExecutionOwnerNodeID:     "openclaw-node",
		ExecutionOwnerAgentID:    "reviewer-alpha",
		CurrentHandoffID:         "handoff-1",
	}

	if task.CoordinationOwnerNodeID == task.ExecutionOwnerNodeID {
		t.Fatalf("expected distinct owners to be representable")
	}
}

func TestRuntimeTaskHasMainAgentBindingReason(t *testing.T) {
	task := RuntimeTask{
		TaskID:                 "task-1",
		MainAgentBindingReason: "resolved_by_policy",
	}
	if task.MainAgentBindingReason != "resolved_by_policy" {
		t.Fatalf("expected main agent binding reason to be persisted")
	}
}
