package handoff

import (
	"context"
	"fmt"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type StoreBackedRouter struct {
	stateStore    internalstore.StateStore
	eventAppender EventAppender
}

func NewStoreBackedRouter(stateStore internalstore.StateStore, eventAppender EventAppender) *StoreBackedRouter {
	return &StoreBackedRouter{stateStore: stateStore, eventAppender: eventAppender}
}

func (r *StoreBackedRouter) InitiateHandoff(ctx context.Context, handoff contractshandoff.HandoffRecord) (contractshandoff.HandoffRecord, error) {
	handoff.HandoffState = contractshandoff.HandoffStateSubmitted.String()
	if err := r.stateStore.SaveHandoff(ctx, handoff); err != nil {
		return contractshandoff.HandoffRecord{}, err
	}

	if r.eventAppender != nil {
		event := contractsruntime.TaskEvent{
			EventID:   fmt.Sprintf("event-%d", time.Now().UTC().UnixNano()),
			TaskID:    handoff.ParentTaskID,
			HandoffID: handoff.HandoffID,
			NodeID:    handoff.SourceNodeID,
			EventType: contractsevents.EventHandoffSubmitted,
			EventTime: time.Now().UTC(),
			Payload: map[string]any{
				"target_node_id": handoff.TargetNodeID,
				"handoff_state":  handoff.HandoffState,
			},
			Actor: handoff.SourceNodeID,
		}
		_ = r.eventAppender.AppendEvent(ctx, event)
	}

	return handoff, nil
}

func (r *StoreBackedRouter) AcceptHandoff(ctx context.Context, handoffID string) error {
	handoff, err := r.stateStore.GetHandoff(ctx, handoffID)
	if err != nil {
		return err
	}
	currentState := contractshandoff.HandoffState(handoff.HandoffState)
	nextState := contractshandoff.HandoffStateAccepted
	if !currentState.CanTransitionTo(nextState) {
		return fmt.Errorf("invalid handoff transition from %s to %s", handoff.HandoffState, nextState)
	}
	handoff.HandoffState = nextState.String()
	if err := r.stateStore.SaveHandoff(ctx, handoff); err != nil {
		return err
	}

	if r.eventAppender != nil {
		event := contractsruntime.TaskEvent{
			EventID:   fmt.Sprintf("event-%d", time.Now().UTC().UnixNano()),
			TaskID:    handoff.ParentTaskID,
			HandoffID: handoff.HandoffID,
			NodeID:    handoff.TargetNodeID,
			EventType: contractsevents.EventHandoffAccepted,
			EventTime: time.Now().UTC(),
			Payload: map[string]any{
				"source_node_id": handoff.SourceNodeID,
				"handoff_state":  handoff.HandoffState,
			},
			Actor: handoff.TargetNodeID,
		}
		_ = r.eventAppender.AppendEvent(ctx, event)
	}

	return nil
}

func (r *StoreBackedRouter) RejectHandoff(ctx context.Context, handoffID string, reason string) error {
	handoff, err := r.stateStore.GetHandoff(ctx, handoffID)
	if err != nil {
		return err
	}
	currentState := contractshandoff.HandoffState(handoff.HandoffState)
	nextState := contractshandoff.HandoffStateRejected
	if !currentState.CanTransitionTo(nextState) {
		return fmt.Errorf("invalid handoff transition from %s to %s", handoff.HandoffState, nextState)
	}
	handoff.HandoffState = nextState.String()
	if err := r.stateStore.SaveHandoff(ctx, handoff); err != nil {
		return err
	}

	if r.eventAppender != nil {
		event := contractsruntime.TaskEvent{
			EventID:   fmt.Sprintf("event-%d", time.Now().UTC().UnixNano()),
			TaskID:    handoff.ParentTaskID,
			HandoffID: handoff.HandoffID,
			NodeID:    handoff.TargetNodeID,
			EventType: contractsevents.EventHandoffRejected,
			EventTime: time.Now().UTC(),
			Payload: map[string]any{
				"source_node_id": handoff.SourceNodeID,
				"handoff_state":  handoff.HandoffState,
				"reason":         reason,
			},
			Actor: handoff.TargetNodeID,
		}
		_ = r.eventAppender.AppendEvent(ctx, event)
	}

	return nil
}

func (r *StoreBackedRouter) CompleteHandoff(ctx context.Context, handoffID string, result contractsruntime.TaskResult) error {
	handoff, err := r.stateStore.GetHandoff(ctx, handoffID)
	if err != nil {
		return err
	}
	currentState := contractshandoff.HandoffState(handoff.HandoffState)
	nextState := contractshandoff.HandoffStateCompleted
	if !currentState.CanTransitionTo(nextState) {
		return fmt.Errorf("invalid handoff transition from %s to %s", handoff.HandoffState, nextState)
	}
	handoff.HandoffState = nextState.String()
	handoff.ResultSummary = result.Summary
	completedAt := time.Now().UTC()
	handoff.CompletedAt = &completedAt
	if err := r.stateStore.SaveHandoff(ctx, handoff); err != nil {
		return err
	}

	if r.eventAppender != nil {
		event := contractsruntime.TaskEvent{
			EventID:   fmt.Sprintf("event-%d", time.Now().UTC().UnixNano()),
			TaskID:    handoff.ParentTaskID,
			HandoffID: handoff.HandoffID,
			NodeID:    handoff.TargetNodeID,
			EventType: contractsevents.EventHandoffCompleted,
			EventTime: time.Now().UTC(),
			Payload: map[string]any{
				"source_node_id": handoff.SourceNodeID,
				"handoff_state":  handoff.HandoffState,
				"result_summary": handoff.ResultSummary,
			},
			Actor: handoff.TargetNodeID,
		}
		_ = r.eventAppender.AppendEvent(ctx, event)
	}

	return nil
}
