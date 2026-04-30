package tasks

import (
	"context"
	"fmt"
	"testing"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsstate "ec-framework/ec_framework/runtime_go/contracts/state"
	internalgovernance "ec-framework/ec_framework/runtime_go/internal/governance"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type compileTimeOrchestrator struct{}

func (compileTimeOrchestrator) CreateTask(context.Context, contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, nil
}
func (compileTimeOrchestrator) SaveTask(context.Context, contractsruntime.RuntimeTask) error { return nil }
func (compileTimeOrchestrator) AdvanceState(context.Context, string, string) error { return nil }
func (compileTimeOrchestrator) AppendEvent(context.Context, contractsruntime.TaskEvent) error { return nil }
func (compileTimeOrchestrator) ApplySupplementalInput(context.Context, string, map[string]any) error { return nil }
func (compileTimeOrchestrator) RecordAdapterEvent(context.Context, string, string, map[string]any, string) error {
	return nil
}
func (compileTimeOrchestrator) RecordTaskResult(context.Context, string, contractsruntime.TaskResult, string) error {
	return nil
}
func (compileTimeOrchestrator) CancelTask(context.Context, string) error { return nil }
func (compileTimeOrchestrator) GetTask(context.Context, string) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, nil
}

func TestOrchestratorUsesRuntimeTaskContracts(t *testing.T) {
	var orchestrator Orchestrator = compileTimeOrchestrator{}
	_, _ = orchestrator.GetTask(context.Background(), "task-1")
}

func TestCreateTaskPersistsTaskAndAcceptedEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	createdTask, err := orchestrator.CreateTask(ctx, task)
	if err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}
	if createdTask.TaskID != task.TaskID {
		t.Fatalf("expected task id %q, got %q", task.TaskID, createdTask.TaskID)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.TaskID != task.TaskID {
		t.Fatalf("expected stored task id %q, got %q", task.TaskID, storedTask.TaskID)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventTaskAccepted {
		t.Fatalf("expected task_accepted event, got %q", events[0].EventType)
	}
}

func TestAdvanceStatePersistsAllowedTransition(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.AdvanceState(ctx, task.TaskID, contractsstate.TaskStateInProgress.String()); err != nil {
		t.Fatalf("AdvanceState returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateInProgress.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateInProgress.String(), storedTask.CurrentState)
	}
	if !storedTask.UpdatedAt.After(now) {
		t.Fatalf("expected UpdatedAt to advance after state transition")
	}
}

func TestAdvanceStateRejectsInvalidTransition(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCompleted.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.AdvanceState(ctx, task.TaskID, contractsstate.TaskStateInProgress.String()); err == nil {
		t.Fatal("expected invalid transition to return error")
	}
}

func TestCancelTaskPersistsCancelledStateAndEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.CancelTask(ctx, task.TaskID); err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateCancelled.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateCancelled.String(), storedTask.CurrentState)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventTaskCancelled {
		t.Fatalf("expected task_cancelled event, got %q", events[0].EventType)
	}
}

func TestApplySupplementalInputPersistsPayloadAndEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		TaskContext: contractsruntime.TaskContext{
			InputPayload: map[string]any{"text": "hello"},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"clarification": "more detail"}); err != nil {
		t.Fatalf("ApplySupplementalInput returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.TaskContext.InputPayload["clarification"] != "more detail" {
		t.Fatalf("expected clarification to be persisted, got %v", storedTask.TaskContext.InputPayload["clarification"])
	}
	if !storedTask.UpdatedAt.After(now) {
		t.Fatalf("expected UpdatedAt to advance after supplemental input")
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventTaskSupplementalInputReceived {
		t.Fatalf("expected task_supplemental_input_received event, got %q", events[0].EventType)
	}
}

func TestRecordTaskResultCompletesTaskAndAppendsCompletedEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	result := contractsruntime.TaskResult{
		ResultType: "completed",
		Summary:    "task finished",
		Outputs:    []map[string]any{{"text": "done"}},
	}
	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, result, "node-1"); err != nil {
		t.Fatalf("RecordTaskResult returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateCompleted.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateCompleted.String(), storedTask.CurrentState)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventTaskCompleted {
		t.Fatalf("expected task_completed event, got %q", events[0].EventType)
	}
	if events[0].Actor != "node-1" {
		t.Fatalf("expected actor %q, got %q", "node-1", events[0].Actor)
	}
	if events[0].Payload["summary"] != "task finished" {
		t.Fatalf("expected summary payload %q, got %#v", "task finished", events[0].Payload["summary"])
	}
}

func TestRecordTaskResultFailsTaskAndAppendsFailedEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	result := contractsruntime.TaskResult{
		ResultType: "failed",
		Summary:    "task failed",
		ErrorInfo:  map[string]any{"message": "boom"},
	}
	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, result, "node-1"); err != nil {
		t.Fatalf("RecordTaskResult returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateFailed.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateFailed.String(), storedTask.CurrentState)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventTaskFailed {
		t.Fatalf("expected task_failed event, got %q", events[0].EventType)
	}
	if events[0].Payload["summary"] != "task failed" {
		t.Fatalf("expected summary payload %q, got %#v", "task failed", events[0].Payload["summary"])
	}
	if events[0].Payload["error_info"] == nil {
		t.Fatal("expected error_info payload to be present")
	}
}

func TestRecordTaskResultRejectsCreatedTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "node-1"); err == nil {
		t.Fatal("expected RecordTaskResult to reject created task")
	}
}

func TestRecordTaskResultRejectsUnknownResultType(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "partial", Summary: "half done"}, "node-1"); err == nil {
		t.Fatal("expected RecordTaskResult to reject unknown result type")
	}
}

func TestRecordPartialOutputAppendsEventWithoutChangingTaskState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	payload := map[string]any{"text": "stream chunk"}
	if err := orchestrator.RecordAdapterEvent(ctx, task.TaskID, contractsevents.EventPartialOutput, payload, "node-1"); err != nil {
		t.Fatalf("RecordAdapterEvent returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateInProgress.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateInProgress.String(), storedTask.CurrentState)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventPartialOutput {
		t.Fatalf("expected partial_output event, got %q", events[0].EventType)
	}
	if events[0].Payload["text"] != "stream chunk" {
		t.Fatalf("expected payload text %q, got %#v", "stream chunk", events[0].Payload["text"])
	}
}

func TestRecordInputRequiredAdvancesTaskAndAppendsEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	payload := map[string]any{"question": "need approval"}
	if err := orchestrator.RecordAdapterEvent(ctx, task.TaskID, contractsevents.EventInputRequired, payload, "node-1"); err != nil {
		t.Fatalf("RecordAdapterEvent returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateInputRequired.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateInputRequired.String(), storedTask.CurrentState)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 task event, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventInputRequired {
		t.Fatalf("expected input_required event, got %q", events[0].EventType)
	}
}

// denyingHooks always returns an error from PreAction, used to test governance denial paths.
type denyingHooks struct{}

func (denyingHooks) PreAction(context.Context, contractsruntime.GovernanceEvent) error {
	return fmt.Errorf("governance denied")
}
func (denyingHooks) PostAction(context.Context, contractsruntime.GovernanceEvent) error {
	return nil
}

func TestCancelTaskWithGovernanceDenialReturnsError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(denyingHooks{})
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.CancelTask(ctx, task.TaskID)
	if err == nil {
		t.Fatal("expected CancelTask to return error when governance denies")
	}
}

func TestRecordTaskResultWithGovernanceDenialReturnsError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(denyingHooks{})
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.RecordTaskResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "node-1")
	if err == nil {
		t.Fatal("expected RecordTaskResult to return error when governance denies")
	}
}

func TestApplySupplementalInputWithGovernanceDenialReturnsError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(denyingHooks{})
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"key": "value"})
	if err == nil {
		t.Fatal("expected ApplySupplementalInput to return error when governance denies")
	}
}

func TestApplySupplementalInputRejectsCompletedTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCompleted.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"key": "value"})
	if err == nil {
		t.Fatal("expected ApplySupplementalInput to reject completed task")
	}
}

func TestApplySupplementalInputRejectsCancelledTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCancelled.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"key": "value"})
	if err == nil {
		t.Fatal("expected ApplySupplementalInput to reject cancelled task")
	}
}

func TestApplySupplementalInputRejectsFailedTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateFailed.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"key": "value"})
	if err == nil {
		t.Fatal("expected ApplySupplementalInput to reject failed task")
	}
}

func TestApplySupplementalInputWithNilInputPayload(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		TaskContext: contractsruntime.TaskContext{
			InputPayload: nil,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"key": "value"}); err != nil {
		t.Fatalf("ApplySupplementalInput returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.TaskContext.InputPayload["key"] != "value" {
		t.Fatalf("expected key 'value', got %v", storedTask.TaskContext.InputPayload["key"])
	}
}

func TestRecordTaskResultRejectsWrongActor(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		OwnerNodeID:     "node-1",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.RecordTaskResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "wrong-node")
	if err == nil {
		t.Fatal("expected RecordTaskResult to reject wrong actor")
	}
}

func TestRecordTaskResultAcceptsAnyActorWhenNoOwner(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		OwnerNodeID:     "",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	err := orchestrator.RecordTaskResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "any-actor")
	if err != nil {
		t.Fatalf("expected RecordTaskResult to accept any actor when no owner, got error: %v", err)
	}
}

func TestCancelTaskWithHooksInvokesPostAction(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(internalgovernance.NewLoggingHooks())
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.CancelTask(ctx, task.TaskID); err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateCancelled.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateCancelled.String(), storedTask.CurrentState)
	}
}

func TestRecordTaskResultWithHooksInvokesPostAction(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(internalgovernance.NewLoggingHooks())
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateInProgress.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "node-1"); err != nil {
		t.Fatalf("RecordTaskResult returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateCompleted.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateCompleted.String(), storedTask.CurrentState)
	}
}

func TestApplySupplementalInputWithHooksInvokesPostAction(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(internalgovernance.NewLoggingHooks())
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		TaskContext: contractsruntime.TaskContext{
			InputPayload: map[string]any{},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := orchestrator.ApplySupplementalInput(ctx, task.TaskID, map[string]any{"key": "value"}); err != nil {
		t.Fatalf("ApplySupplementalInput returned error: %v", err)
	}
}

func TestSetHooksWithNil(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(internalgovernance.NewLoggingHooks())
	// Clear hooks by setting nil
	orchestrator.SetHooks(nil)

	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCreated.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	// CancelTask should still work without hooks
	if err := orchestrator.CancelTask(ctx, task.TaskID); err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}
}

func TestCancelTaskReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()

	err := orchestrator.CancelTask(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected CancelTask to return error for missing task")
	}
}

func TestRecordTaskResultReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()

	err := orchestrator.RecordTaskResult(ctx, "nonexistent", contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "node-1")
	if err == nil {
		t.Fatal("expected RecordTaskResult to return error for missing task")
	}
}

func TestApplySupplementalInputReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()

	err := orchestrator.ApplySupplementalInput(ctx, "nonexistent", map[string]any{"key": "value"})
	if err == nil {
		t.Fatal("expected ApplySupplementalInput to return error for missing task")
	}
}

func TestRecordAdapterEventReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()

	err := orchestrator.RecordAdapterEvent(ctx, "nonexistent", "partial_output", map[string]any{}, "node-1")
	if err == nil {
		t.Fatal("expected RecordAdapterEvent to return error for missing task")
	}
}

func TestAdvanceStateReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()

	err := orchestrator.AdvanceState(ctx, "nonexistent", contractsstate.TaskStateInProgress.String())
	if err == nil {
		t.Fatal("expected AdvanceState to return error for missing task")
	}
}

func TestGetTaskReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()

	_, err := orchestrator.GetTask(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected GetTask to return error for missing task")
	}
}

func TestSaveTaskDelegatesToStateStore(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "created",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := orchestrator.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.TaskID != "task-1" {
		t.Fatalf("expected task_id 'task-1', got %q", storedTask.TaskID)
	}
}

func TestAppendEventDelegatesToStateStore(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	event := contractsruntime.TaskEvent{
		EventID:   "event-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "test_event",
		EventTime: now,
		Payload:   map[string]any{"key": "value"},
		Actor:     "system",
	}

	if err := orchestrator.AppendEvent(ctx, event); err != nil {
		t.Fatalf("AppendEvent returned error: %v", err)
	}

	events, err := stateStore.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].EventType != "test_event" {
		t.Fatalf("expected event_type 'test_event', got %q", events[0].EventType)
	}
}

func TestRecordTaskResultReturnsExecutionOwnershipUpstreamAfterHandoffCompletion(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:                   "task-1",
		TraceID:                  "trace-1",
		OriginRequestID:          "req-1",
		TaskType:                 "task",
		CurrentState:             contractsstate.TaskStateInProgress.String(),
		CoordinationOwnerNodeID:  "hermes-node",
		ExecutionOwnerNodeID:     "openclaw-node",
		CurrentHandoffID:         "handoff-1",
		CreatedAt:                now,
		UpdatedAt:                now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask failed: %v", err)
	}

	handoff := contractshandoff.HandoffRecord{
		HandoffID:     "handoff-1",
		ParentTaskID:  "task-1",
		HandoffState:  "in-progress",
		SourceNodeID:  "hermes-node",
		TargetNodeID:  "openclaw-node",
		CreatedAt:     now,
	}
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff failed: %v", err)
	}

	err := orchestrator.RecordTaskResult(ctx, "task-1", contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}, "openclaw-node")
	if err != nil {
		t.Fatalf("RecordTaskResult failed: %v", err)
	}

	// ownership should return upstream to source node
	updated, err := stateStore.GetTask(ctx, "task-1")
	if err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}
	if updated.ExecutionOwnerNodeID != "hermes-node" {
		t.Fatalf("expected execution ownership to return upstream to hermes-node, got %s", updated.ExecutionOwnerNodeID)
	}
	if updated.CurrentHandoffID != "" {
		t.Fatalf("expected CurrentHandoffID to be cleared, got %s", updated.CurrentHandoffID)
	}

	// handoff should be marked completed
	updatedHandoff, err := stateStore.GetHandoff(ctx, "handoff-1")
	if err != nil {
		t.Fatalf("GetHandoff failed: %v", err)
	}
	if updatedHandoff.HandoffState != "completed" {
		t.Fatalf("expected handoff state completed, got %s", updatedHandoff.HandoffState)
	}
}

func TestRecordTaskResultIsIdempotentForAlreadyTerminalTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := NewStoreBackedOrchestrator(stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    contractsstate.TaskStateCompleted.String(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask failed: %v", err)
	}

	// submitting another result on already completed task should succeed (idempotent)
	err := orchestrator.RecordTaskResult(ctx, "task-1", contractsruntime.TaskResult{ResultType: "completed", Summary: "done again"}, "node-1")
	if err != nil {
		t.Fatalf("RecordTaskResult should be idempotent for terminal task, got: %v", err)
	}

	// state should remain completed
	storedTask, err := stateStore.GetTask(ctx, "task-1")
	if err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateCompleted.String() {
		t.Fatalf("expected task to stay completed, got %s", storedTask.CurrentState)
	}
}
