package handoff

import "testing"

func TestBuildHandoffRecordCapturesRoutingAndTaskContext(t *testing.T) {
	record := BuildHandoffRecord(BuildInput{
		TaskID:         "task-1",
		SourceNodeID:   "hermes-node",
		TargetNodeID:   "openclaw-node",
		RoutingHint:    "requires_execution",
		TaskContext:    map[string]any{"goal": "collect logs"},
		Constraints:    map[string]any{"timeout_seconds": 30},
		IterationIndex: 1,
	})
	if record.TargetNodeID != "openclaw-node" {
		t.Fatalf("expected openclaw-node, got %q", record.TargetNodeID)
	}
	if record.HandoffPackage["routing_suggestion"] != "requires_execution" {
		t.Fatalf("expected routing suggestion to be recorded")
	}
}
