package handoff

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHandoffRecordJSONRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	completedAt := now.Add(5 * time.Minute)

	record := HandoffRecord{
		HandoffID:      "ho-1",
		ParentTaskID:   "task-1",
		ChildTaskID:    "task-2",
		SourceNodeID:   "node-a",
		TargetNodeID:   "node-b",
		HandoffPackage: map[string]any{"key": "value"},
		HandoffState:   string(HandoffStateAccepted),
		CreatedAt:      now,
		CompletedAt:    &completedAt,
		ResultSummary:  "success",
	}

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("failed to marshal HandoffRecord: %v", err)
	}

	var decoded HandoffRecord
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal HandoffRecord: %v", err)
	}

	if decoded.HandoffID != record.HandoffID {
		t.Errorf("HandoffID = %q, want %q", decoded.HandoffID, record.HandoffID)
	}
	if decoded.ParentTaskID != record.ParentTaskID {
		t.Errorf("ParentTaskID = %q, want %q", decoded.ParentTaskID, record.ParentTaskID)
	}
	if decoded.ChildTaskID != record.ChildTaskID {
		t.Errorf("ChildTaskID = %q, want %q", decoded.ChildTaskID, record.ChildTaskID)
	}
	if decoded.SourceNodeID != record.SourceNodeID {
		t.Errorf("SourceNodeID = %q, want %q", decoded.SourceNodeID, record.SourceNodeID)
	}
	if decoded.TargetNodeID != record.TargetNodeID {
		t.Errorf("TargetNodeID = %q, want %q", decoded.TargetNodeID, record.TargetNodeID)
	}
	if decoded.HandoffState != record.HandoffState {
		t.Errorf("HandoffState = %q, want %q", decoded.HandoffState, record.HandoffState)
	}
	if decoded.ResultSummary != record.ResultSummary {
		t.Errorf("ResultSummary = %q, want %q", decoded.ResultSummary, record.ResultSummary)
	}
	if decoded.CompletedAt == nil {
		t.Fatal("CompletedAt should not be nil")
	}
	if !decoded.CompletedAt.Equal(completedAt) {
		t.Errorf("CompletedAt = %v, want %v", *decoded.CompletedAt, completedAt)
	}
}

func TestHandoffRecordOptionalFieldsOmitted(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	record := HandoffRecord{
		HandoffID:      "ho-2",
		ParentTaskID:   "task-1",
		SourceNodeID:   "node-a",
		TargetNodeID:   "node-b",
		HandoffPackage: nil,
		HandoffState:   string(HandoffStateCreated),
		CreatedAt:      now,
	}

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("failed to marshal HandoffRecord: %v", err)
	}

	// Verify optional fields are omitted from JSON
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal into raw map: %v", err)
	}

	if _, exists := raw["child_task_id"]; exists {
		t.Error("child_task_id should be omitted when empty")
	}
	if _, exists := raw["completed_at"]; exists {
		t.Error("completed_at should be omitted when nil")
	}
	if _, exists := raw["result_summary"]; exists {
		t.Error("result_summary should be omitted when empty")
	}
}

func TestHandoffRecordWithNilCompletedAt(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	record := HandoffRecord{
		HandoffID:      "ho-3",
		ParentTaskID:   "task-1",
		SourceNodeID:   "node-a",
		TargetNodeID:   "node-b",
		HandoffPackage: map[string]any{},
		HandoffState:   string(HandoffStateInProgress),
		CreatedAt:      now,
		CompletedAt:    nil,
	}

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded HandoffRecord
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.CompletedAt != nil {
		t.Errorf("CompletedAt should be nil, got %v", *decoded.CompletedAt)
	}
}

func TestHandoffRecordEmptyValues(t *testing.T) {
	record := HandoffRecord{}

	if record.HandoffID != "" {
		t.Errorf("expected empty HandoffID, got %q", record.HandoffID)
	}
	if record.ParentTaskID != "" {
		t.Errorf("expected empty ParentTaskID, got %q", record.ParentTaskID)
	}
	if record.ChildTaskID != "" {
		t.Errorf("expected empty ChildTaskID, got %q", record.ChildTaskID)
	}
	if record.SourceNodeID != "" {
		t.Errorf("expected empty SourceNodeID, got %q", record.SourceNodeID)
	}
	if record.TargetNodeID != "" {
		t.Errorf("expected empty TargetNodeID, got %q", record.TargetNodeID)
	}
	if record.HandoffState != "" {
		t.Errorf("expected empty HandoffState, got %q", record.HandoffState)
	}
	if record.CompletedAt != nil {
		t.Error("expected nil CompletedAt")
	}
	if record.ResultSummary != "" {
		t.Errorf("expected empty ResultSummary, got %q", record.ResultSummary)
	}
}

func TestHandoffRecordHandoffPackageWithComplexData(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	record := HandoffRecord{
		HandoffID:    "ho-4",
		ParentTaskID: "task-1",
		SourceNodeID: "node-a",
		TargetNodeID: "node-b",
		HandoffPackage: map[string]any{
			"nested": map[string]any{
				"inner": []any{1, 2, 3},
			},
			"flag":   true,
			"count":  float64(42),
			"string": "hello",
		},
		HandoffState: string(HandoffStateSubmitted),
		CreatedAt:    now,
	}

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded HandoffRecord
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.HandoffID != "ho-4" {
		t.Errorf("HandoffID = %q, want %q", decoded.HandoffID, "ho-4")
	}

	pkg, ok := decoded.HandoffPackage["nested"].(map[string]any)
	if !ok {
		t.Fatal("nested field should be a map")
	}
	inner, ok := pkg["inner"].([]any)
	if !ok || len(inner) != 3 {
		t.Fatalf("nested.inner should have 3 elements, got %v", pkg["inner"])
	}
}
