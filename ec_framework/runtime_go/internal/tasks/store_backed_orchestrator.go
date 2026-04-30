package tasks

import (
	"context"
	"fmt"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsstate "ec-framework/ec_framework/runtime_go/contracts/state"
	internalgovernance "ec-framework/ec_framework/runtime_go/internal/governance"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type StoreBackedOrchestrator struct {
	stateStore internalstore.StateStore
	hooks      internalgovernance.Hooks
}

func NewStoreBackedOrchestrator(stateStore internalstore.StateStore) *StoreBackedOrchestrator {
	return &StoreBackedOrchestrator{stateStore: stateStore}
}

// SetHooks configures the governance hooks invoked before and after
// high-risk operations.  It is safe to call with nil to clear hooks.
func (o *StoreBackedOrchestrator) SetHooks(hooks internalgovernance.Hooks) {
	o.hooks = hooks
}

func (o *StoreBackedOrchestrator) CreateTask(ctx context.Context, task contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error) {
	if err := o.stateStore.SaveTask(ctx, task); err != nil {
		return contractsruntime.RuntimeTask{}, fmt.Errorf("save task %s: %w", task.TaskID, err)
	}

	now := time.Now().UTC()
	event := contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", now.UnixNano()),
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		EventType: contractsevents.EventTaskAccepted,
		EventTime: now,
		Payload: map[string]any{
			"request_id": task.OriginRequestID,
			"task_type":  task.TaskType,
		},
		Actor: task.OriginRequestID,
	}
	if err := o.stateStore.AppendEvent(ctx, event); err != nil {
		return contractsruntime.RuntimeTask{}, fmt.Errorf("append event for task %s: %w", task.TaskID, err)
	}

	return task, nil
}

func (o *StoreBackedOrchestrator) SaveTask(ctx context.Context, task contractsruntime.RuntimeTask) error {
	if err := o.stateStore.SaveTask(ctx, task); err != nil {
		return fmt.Errorf("save task %s: %w", task.TaskID, err)
	}
	return nil
}

func (o *StoreBackedOrchestrator) AppendEvent(ctx context.Context, event contractsruntime.TaskEvent) error {
	if err := o.stateStore.AppendEvent(ctx, event); err != nil {
		return fmt.Errorf("append event %s for task %s: %w", event.EventID, event.TaskID, err)
	}
	return nil
}

func (o *StoreBackedOrchestrator) AdvanceState(ctx context.Context, taskID string, nextState string) error {
	task, err := o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s for state advance: %w", taskID, err)
	}

	currentState := contractsstate.TaskExecutionState(task.CurrentState)
	targetState := contractsstate.TaskExecutionState(nextState)
	if !currentState.CanTransitionTo(targetState) {
		return fmt.Errorf("invalid task state transition from %s to %s", task.CurrentState, nextState)
	}

	task.CurrentState = nextState
	task.UpdatedAt = time.Now().UTC()
	if err := o.stateStore.SaveTask(ctx, task); err != nil {
		return fmt.Errorf("save task %s after state advance: %w", taskID, err)
	}
	return nil
}

func (o *StoreBackedOrchestrator) ApplySupplementalInput(ctx context.Context, taskID string, payload map[string]any) error {
	task, err := o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s: %w", taskID, err)
	}

	actor := task.OriginRequestID

	govEvent := contractsruntime.GovernanceEvent{
		EventType: "supplemental_input_applied",
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		NodeID:    task.OwnerNodeID,
		EventTime: time.Now().UTC(),
		Payload:   payload,
		Actor:     actor,
	}

	if o.hooks != nil {
		if err := o.hooks.PreAction(ctx, govEvent); err != nil {
			return fmt.Errorf("governance pre-action denied: %w", err)
		}
	}

	currentState := contractsstate.TaskExecutionState(task.CurrentState)
	if currentState == contractsstate.TaskStateCompleted || currentState == contractsstate.TaskStateCancelled || currentState == contractsstate.TaskStateFailed {
		return fmt.Errorf("cannot apply supplemental input in state %s", task.CurrentState)
	}

	if task.TaskContext.InputPayload == nil {
		task.TaskContext.InputPayload = map[string]any{}
	}
	for key, value := range payload {
		task.TaskContext.InputPayload[key] = value
	}
	task.UpdatedAt = time.Now().UTC()
	if err := o.stateStore.SaveTask(ctx, task); err != nil {
		return fmt.Errorf("save task %s: %w", taskID, err)
	}

	now := time.Now().UTC()
	if err := o.stateStore.AppendEvent(ctx, contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", now.UnixNano()),
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		EventType: contractsevents.EventTaskSupplementalInputReceived,
		EventTime: now,
		Payload:   payload,
		Actor:     actor,
	}); err != nil {
		return fmt.Errorf("append supplemental input event for task %s: %w", taskID, err)
	}

	if o.hooks != nil {
		_ = o.hooks.PostAction(ctx, govEvent)
	}

	return nil
}
func (o *StoreBackedOrchestrator) RecordAdapterEvent(ctx context.Context, taskID string, eventType string, payload map[string]any, actor string) error {
	task, err := o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s for adapter event: %w", taskID, err)
	}

	if eventType == contractsevents.EventInputRequired {
		if err := o.AdvanceState(ctx, taskID, contractsstate.TaskStateInputRequired.String()); err != nil {
			return fmt.Errorf("advance task %s to input_required: %w", taskID, err)
		}
		task, err = o.stateStore.GetTask(ctx, taskID)
		if err != nil {
			return fmt.Errorf("get task %s after state advance: %w", taskID, err)
		}
	}

	now := time.Now().UTC()
	if err := o.stateStore.AppendEvent(ctx, contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", now.UnixNano()),
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		EventType: eventType,
		EventTime: now,
		Payload:   payload,
		Actor:     actor,
	}); err != nil {
		return fmt.Errorf("append adapter event for task %s: %w", taskID, err)
	}
	return nil
}

func (o *StoreBackedOrchestrator) RecordTaskResult(ctx context.Context, taskID string, result contractsruntime.TaskResult, actor string) error {
	task, err := o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s for result: %w", taskID, err)
	}

	if isTerminalState(task.CurrentState) {
		return nil
	}

	ownershipReturned := false
	if task.CurrentHandoffID != "" && task.ExecutionOwnerNodeID != "" && actor == task.ExecutionOwnerNodeID {
		handoff, handoffErr := o.stateStore.GetHandoff(ctx, task.CurrentHandoffID)
		if handoffErr != nil {
			return fmt.Errorf("get handoff %s for task %s: %w", task.CurrentHandoffID, taskID, handoffErr)
		}
		handoff.HandoffState = contractshandoff.HandoffStateCompleted.String()
		now := time.Now().UTC()
		handoff.CompletedAt = &now
		handoff.ResultSummary = result.Summary
		if err := o.stateStore.SaveHandoff(ctx, handoff); err != nil {
			return fmt.Errorf("save handoff %s closure: %w", handoff.HandoffID, err)
		}
		task.ExecutionOwnerNodeID = handoff.SourceNodeID
		task.CurrentHandoffID = ""
		task.UpdatedAt = now
		if err := o.stateStore.SaveTask(ctx, task); err != nil {
			return fmt.Errorf("save task %s ownership return: %w", taskID, err)
		}
		ownershipReturned = true
	}

	if task.OwnerNodeID != "" && !ownershipReturned && actor != task.OwnerNodeID {
		return fmt.Errorf("result actor %s does not own task %s", actor, taskID)
	}

	nextState := ""
	eventType := ""
	payload := map[string]any{
		"result_type": result.ResultType,
		"summary":     result.Summary,
		"outputs":     result.Outputs,
	}
	switch result.ResultType {
	case contractsstate.TaskStateCompleted.String():
		nextState = contractsstate.TaskStateCompleted.String()
		eventType = contractsevents.EventTaskCompleted
	case contractsstate.TaskStateFailed.String():
		nextState = contractsstate.TaskStateFailed.String()
		eventType = contractsevents.EventTaskFailed
		payload["error_info"] = result.ErrorInfo
	default:
		return fmt.Errorf("unsupported task result type %s", result.ResultType)
	}

	govEvent := contractsruntime.GovernanceEvent{
		EventType: "task_result_recorded",
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		NodeID:    actor,
		EventTime: time.Now().UTC(),
		Payload:   map[string]any{"result_type": result.ResultType},
		Actor:     actor,
	}

	if o.hooks != nil {
		if err := o.hooks.PreAction(ctx, govEvent); err != nil {
			return fmt.Errorf("governance pre-action denied: %w", err)
		}
	}

	if err := o.AdvanceState(ctx, taskID, nextState); err != nil {
		return fmt.Errorf("advance task %s to %s: %w", taskID, nextState, err)
	}

	task, err = o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s after state advance: %w", taskID, err)
	}

	now := time.Now().UTC()
	if err := o.stateStore.AppendEvent(ctx, contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", now.UnixNano()),
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		EventType: eventType,
		EventTime: now,
		Payload:   payload,
		Actor:     actor,
	}); err != nil {
		return fmt.Errorf("append result event for task %s: %w", taskID, err)
	}

	if o.hooks != nil {
		_ = o.hooks.PostAction(ctx, govEvent)
	}

	return nil
}
func (o *StoreBackedOrchestrator) CancelTask(ctx context.Context, taskID string) error {
	task, err := o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s for cancel: %w", taskID, err)
	}

	actor := task.OriginRequestID

	govEvent := contractsruntime.GovernanceEvent{
		EventType: "task_cancelled",
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		NodeID:    task.OwnerNodeID,
		EventTime: time.Now().UTC(),
		Payload:   map[string]any{"task_id": taskID},
		Actor:     actor,
	}

	if o.hooks != nil {
		if err := o.hooks.PreAction(ctx, govEvent); err != nil {
			return fmt.Errorf("governance pre-action denied: %w", err)
		}
	}

	if err := o.AdvanceState(ctx, taskID, contractsstate.TaskStateCancelled.String()); err != nil {
		return fmt.Errorf("advance task %s to cancelled: %w", taskID, err)
	}

	task, err = o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s after cancel: %w", taskID, err)
	}

	now := time.Now().UTC()
	if err := o.stateStore.AppendEvent(ctx, contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", now.UnixNano()),
		TraceID:   task.TraceID,
		TaskID:    task.TaskID,
		EventType: contractsevents.EventTaskCancelled,
		EventTime: now,
		Payload: map[string]any{
			"task_id": task.TaskID,
		},
		Actor: actor,
	}); err != nil {
		return fmt.Errorf("append cancel event for task %s: %w", taskID, err)
	}

	if o.hooks != nil {
		_ = o.hooks.PostAction(ctx, govEvent)
	}

	return nil
}

func isTerminalState(state string) bool {
	switch contractsstate.TaskExecutionState(state) {
	case contractsstate.TaskStateCompleted, contractsstate.TaskStateFailed, contractsstate.TaskStateCancelled:
		return true
	}
	return false
}

func (o *StoreBackedOrchestrator) GetTask(ctx context.Context, taskID string) (contractsruntime.RuntimeTask, error) {
	task, err := o.stateStore.GetTask(ctx, taskID)
	if err != nil {
		return contractsruntime.RuntimeTask{}, fmt.Errorf("get task %s: %w", taskID, err)
	}
	return task, nil
}
