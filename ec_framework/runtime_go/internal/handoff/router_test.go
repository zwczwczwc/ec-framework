package handoff

import (
	"context"
	"testing"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	"ec-framework/ec_framework/runtime_go/internal/testutil"
)

type compileTimeRouter struct{}

func (compileTimeRouter) InitiateHandoff(context.Context, contractshandoff.HandoffRecord) (contractshandoff.HandoffRecord, error) {
	return contractshandoff.HandoffRecord{}, nil
}
func (compileTimeRouter) AcceptHandoff(context.Context, string) error { return nil }
func (compileTimeRouter) RejectHandoff(context.Context, string, string) error { return nil }
func (compileTimeRouter) CompleteHandoff(context.Context, string, contractsruntime.TaskResult) error {
	return nil
}

func TestRouterUsesHandoffContracts(t *testing.T) {
	var router Router = compileTimeRouter{}
	_, _ = router.InitiateHandoff(context.Background(), contractshandoff.HandoffRecord{})
}

func TestStoreBackedRouterInitiatesAndAcceptsHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffPackage: map[string]any{
			"goal": "delegate task",
		},
		HandoffState: contractshandoff.HandoffStateCreated.String(),
		CreatedAt:    now,
	}

	storedHandoff, err := router.InitiateHandoff(ctx, handoff)
	if err != nil {
		t.Fatalf("InitiateHandoff returned error: %v", err)
	}
	if storedHandoff.HandoffID != handoff.HandoffID {
		t.Fatalf("expected handoff id %q, got %q", handoff.HandoffID, storedHandoff.HandoffID)
	}

	if err := router.AcceptHandoff(ctx, handoff.HandoffID); err != nil {
		t.Fatalf("AcceptHandoff returned error: %v", err)
	}

	persisted, err := stateStore.GetHandoff(ctx, handoff.HandoffID)
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if persisted.HandoffState != contractshandoff.HandoffStateAccepted.String() {
		t.Fatalf("expected handoff state %q, got %q", contractshandoff.HandoffStateAccepted.String(), persisted.HandoffState)
	}
}

func TestStoreBackedRouterRejectsSubmittedHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:     "handoff-2",
		ParentTaskID:  "task-1",
		SourceNodeID:  "node-1",
		TargetNodeID:  "node-2",
		HandoffState:  contractshandoff.HandoffStateSubmitted.String(),
		CreatedAt:     now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	if err := router.RejectHandoff(ctx, handoff.HandoffID, "node unavailable"); err != nil {
		t.Fatalf("RejectHandoff returned error: %v", err)
	}

	persisted, err := stateStore.GetHandoff(ctx, handoff.HandoffID)
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if persisted.HandoffState != contractshandoff.HandoffStateRejected.String() {
		t.Fatalf("expected handoff state %q, got %q", contractshandoff.HandoffStateRejected.String(), persisted.HandoffState)
	}
}

func TestStoreBackedRouterCompletesInProgressHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)

	handoff := contractshandoff.HandoffRecord{
		HandoffID:     "handoff-3",
		ParentTaskID:  "task-1",
		SourceNodeID:  "node-1",
		TargetNodeID:  "node-2",
		HandoffState:  contractshandoff.HandoffStateInProgress.String(),
		CreatedAt:     now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	if err := router.CompleteHandoff(ctx, handoff.HandoffID, contractsruntime.TaskResult{Summary: "done"}); err != nil {
		t.Fatalf("CompleteHandoff returned error: %v", err)
	}

	persisted, err := stateStore.GetHandoff(ctx, handoff.HandoffID)
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if persisted.HandoffState != contractshandoff.HandoffStateCompleted.String() {
		t.Fatalf("expected handoff state %q, got %q", contractshandoff.HandoffStateCompleted.String(), persisted.HandoffState)
	}
	if persisted.ResultSummary != "done" {
		t.Fatalf("expected result summary %q, got %q", "done", persisted.ResultSummary)
	}
	if persisted.CompletedAt == nil {
		t.Fatal("expected CompletedAt to be populated")
	}
}


func TestStoreBackedRouterEmitsEventOnAcceptHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	router := NewStoreBackedRouter(stateStore, mockAppender)
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-evt-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffPackage: map[string]any{
			"goal": "delegate task",
		},
		HandoffState: contractshandoff.HandoffStateCreated.String(),
		CreatedAt:    now,
	}

	storedHandoff, err := router.InitiateHandoff(ctx, handoff)
	if err != nil {
		t.Fatalf("InitiateHandoff returned error: %v", err)
	}
	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after InitiateHandoff, got %d", mockAppender.EventCount())
	}
	submitEvent := mockAppender.LastEvent()
	if submitEvent.EventType != contractsevents.EventHandoffSubmitted {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventHandoffSubmitted, submitEvent.EventType)
	}
	if submitEvent.HandoffID != "handoff-evt-1" {
		t.Fatalf("expected handoff_id %q, got %q", "handoff-evt-1", submitEvent.HandoffID)
	}

	if err := router.AcceptHandoff(ctx, storedHandoff.HandoffID); err != nil {
		t.Fatalf("AcceptHandoff returned error: %v", err)
	}
	if mockAppender.EventCount() != 2 {
		t.Fatalf("expected 2 events after AcceptHandoff, got %d", mockAppender.EventCount())
	}
	acceptEvent := mockAppender.LastEvent()
	if acceptEvent.EventType != contractsevents.EventHandoffAccepted {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventHandoffAccepted, acceptEvent.EventType)
	}
}

func TestStoreBackedRouterEmitsEventOnRejectHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	router := NewStoreBackedRouter(stateStore, mockAppender)
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-rej-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: contractshandoff.HandoffStateSubmitted.String(),
		CreatedAt:    now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	if err := router.RejectHandoff(ctx, handoff.HandoffID, "node unavailable"); err != nil {
		t.Fatalf("RejectHandoff returned error: %v", err)
	}
	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after RejectHandoff, got %d", mockAppender.EventCount())
	}
	rejectEvent := mockAppender.LastEvent()
	if rejectEvent.EventType != contractsevents.EventHandoffRejected {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventHandoffRejected, rejectEvent.EventType)
	}
	if rejectEvent.HandoffID != "handoff-rej-1" {
		t.Fatalf("expected handoff_id %q, got %q", "handoff-rej-1", rejectEvent.HandoffID)
	}
	if rejectEvent.Payload["reason"] != "node unavailable" {
		t.Fatalf("expected reason 'node unavailable', got %v", rejectEvent.Payload["reason"])
	}
}

func TestStoreBackedRouterEmitsEventOnCompleteHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	router := NewStoreBackedRouter(stateStore, mockAppender)
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-comp-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: contractshandoff.HandoffStateInProgress.String(),
		CreatedAt:    now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	if err := router.CompleteHandoff(ctx, handoff.HandoffID, contractsruntime.TaskResult{Summary: "done"}); err != nil {
		t.Fatalf("CompleteHandoff returned error: %v", err)
	}
	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after CompleteHandoff, got %d", mockAppender.EventCount())
	}
	completeEvent := mockAppender.LastEvent()
	if completeEvent.EventType != contractsevents.EventHandoffCompleted {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventHandoffCompleted, completeEvent.EventType)
	}
	if completeEvent.HandoffID != "handoff-comp-1" {
		t.Fatalf("expected handoff_id %q, got %q", "handoff-comp-1", completeEvent.HandoffID)
	}
	if completeEvent.Payload["result_summary"] != "done" {
		t.Fatalf("expected result_summary 'done', got %v", completeEvent.Payload["result_summary"])
	}
}

func TestStoreBackedRouterRejectsInvalidTransitionOnAccept(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC()

	// A completed handoff cannot be accepted
	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-invalid-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: contractshandoff.HandoffStateCompleted.String(),
		CreatedAt:    now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	err := router.AcceptHandoff(ctx, handoff.HandoffID)
	if err == nil {
		t.Fatal("expected AcceptHandoff to return error for invalid transition")
	}
}

func TestStoreBackedRouterRejectsInvalidTransitionOnReject(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC()

	// A completed handoff cannot be rejected
	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-invalid-2",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: contractshandoff.HandoffStateCompleted.String(),
		CreatedAt:    now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	err := router.RejectHandoff(ctx, handoff.HandoffID, "reason")
	if err == nil {
		t.Fatal("expected RejectHandoff to return error for invalid transition")
	}
}

func TestStoreBackedRouterRejectsInvalidTransitionOnComplete(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC()

	// A created handoff cannot be completed
	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-invalid-3",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: contractshandoff.HandoffStateCreated.String(),
		CreatedAt:    now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	err := router.CompleteHandoff(ctx, handoff.HandoffID, contractsruntime.TaskResult{Summary: "done"})
	if err == nil {
		t.Fatal("expected CompleteHandoff to return error for invalid transition")
	}
}

func TestStoreBackedRouterAcceptHandoffReturnsErrorForMissingHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()

	err := router.AcceptHandoff(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected AcceptHandoff to return error for missing handoff")
	}
}

func TestStoreBackedRouterRejectHandoffReturnsErrorForMissingHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()

	err := router.RejectHandoff(ctx, "nonexistent", "reason")
	if err == nil {
		t.Fatal("expected RejectHandoff to return error for missing handoff")
	}
}

func TestStoreBackedRouterCompleteHandoffReturnsErrorForMissingHandoff(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()

	err := router.CompleteHandoff(ctx, "nonexistent", contractsruntime.TaskResult{Summary: "done"})
	if err == nil {
		t.Fatal("expected CompleteHandoff to return error for missing handoff")
	}
}

func TestStoreBackedRouterNoEventAppenderDoesNotPanic(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	router := NewStoreBackedRouter(stateStore, nil)
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-noapp-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: contractshandoff.HandoffStateCreated.String(),
		CreatedAt:    now,
	}

	// InitiateHandoff should not panic when eventAppender is nil
	_, err := router.InitiateHandoff(ctx, handoff)
	if err != nil {
		t.Fatalf("InitiateHandoff returned error: %v", err)
	}

	// AcceptHandoff should not panic when eventAppender is nil
	if err := router.AcceptHandoff(ctx, handoff.HandoffID); err != nil {
		t.Fatalf("AcceptHandoff returned error: %v", err)
	}
}

func TestBuildHandoffRecordCreatesCorrectRecord(t *testing.T) {
	input := BuildInput{
		TaskID:         "task-1",
		SourceNodeID:   "node-1",
		TargetNodeID:   "node-2",
		RoutingHint:    "dispatch",
		TaskContext:    map[string]any{"goal": "delegate"},
		Constraints:    map[string]any{"task_type": "analysis"},
		IterationIndex: 2,
	}
	record := BuildHandoffRecord(input)
	if record.HandoffID != "handoff-task-1-2" {
		t.Fatalf("expected handoff_id 'handoff-task-1-2', got %q", record.HandoffID)
	}
	if record.ParentTaskID != "task-1" {
		t.Fatalf("expected parent_task_id 'task-1', got %q", record.ParentTaskID)
	}
	if record.SourceNodeID != "node-1" {
		t.Fatalf("expected source_node_id 'node-1', got %q", record.SourceNodeID)
	}
	if record.TargetNodeID != "node-2" {
		t.Fatalf("expected target_node_id 'node-2', got %q", record.TargetNodeID)
	}
	if record.HandoffState != contractshandoff.HandoffStateSubmitted.String() {
		t.Fatalf("expected handoff_state %q, got %q", contractshandoff.HandoffStateSubmitted.String(), record.HandoffState)
	}
	if record.HandoffPackage["routing_suggestion"] != "dispatch" {
		t.Fatalf("expected routing_suggestion 'dispatch', got %v", record.HandoffPackage["routing_suggestion"])
	}
	if record.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be populated")
	}
}
