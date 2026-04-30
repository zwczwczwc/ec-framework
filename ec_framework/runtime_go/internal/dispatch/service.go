package dispatch

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsstate "ec-framework/ec_framework/runtime_go/contracts/state"
	internalhandoff "ec-framework/ec_framework/runtime_go/internal/handoff"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalllogging "ec-framework/ec_framework/runtime_go/internal/logging"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

type adapterRegistry interface {
	AdapterForNode(nodeID string) (internaladapters.Adapter, error)
}

type handoffStore interface {
	SaveHandoff(ctx context.Context, handoff contractshandoff.HandoffRecord) error
	GetHandoff(ctx context.Context, handoffID string) (contractshandoff.HandoffRecord, error)
	ListHandoffsForTask(ctx context.Context, taskID string) ([]contractshandoff.HandoffRecord, error)
}

type Service struct {
	orchestrator internaltasks.Orchestrator
	resolver     internalresolver.Service
	registry     adapterRegistry
	bus          internalevents.Bus
	store        handoffStore
}

func NewService(
	orchestrator internaltasks.Orchestrator,
	resolver internalresolver.Service,
	registry adapterRegistry,
	bus internalevents.Bus,
	store handoffStore,
) *Service {
	return &Service{
		orchestrator: orchestrator,
		resolver:     resolver,
		registry:     registry,
		bus:          bus,
		store:        store,
	}
}

func (s *Service) DispatchTask(ctx context.Context, taskID string) error {
	task, err := s.orchestrator.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s for dispatch: %w", taskID, err)
	}

	currentState := contractsstate.TaskExecutionState(task.CurrentState)
	if !currentState.CanTransitionTo(contractsstate.TaskStateInProgress) {
		return fmt.Errorf("invalid task state transition from %s to %s", task.CurrentState, contractsstate.TaskStateInProgress.String())
	}

	nodeID, err := s.resolver.Resolve(ctx, task.TaskContext)
	if err != nil {
		return fmt.Errorf("resolve task %s: %w", taskID, err)
	}

	internalllogging.LogAttrs(ctx, slog.LevelInfo, "task resolved to node",
		slog.String("task_id", taskID),
		slog.String("node_id", nodeID),
	)

	adapter, err := s.registry.AdapterForNode(nodeID)
	if err != nil {
		return fmt.Errorf("adapter for node %s: %w", nodeID, err)
	}

	payload := internaladapters.TaskPayload{
		"task_id":   task.TaskID,
		"goal":      task.TaskContext.Goal,
		"raw_input": task.TaskContext.InputPayload,
	}
	for key, value := range task.TaskContext.InputPayload {
		payload[key] = value
	}

	if targetAgentID, ok := task.TaskContext.InputPayload["target_agent_id"]; ok {
		internalllogging.LogAttrs(ctx, slog.LevelInfo, "dispatch includes target_agent_id hint",
			slog.String("task_id", taskID),
			slog.Any("target_agent_id", targetAgentID),
		)
	}

	receipt, err := adapter.SubmitTask(ctx, payload)
	if err != nil {
		return fmt.Errorf("submit task %s to adapter: %w", taskID, err)
	}
	if !receipt.Accepted {
		internalllogging.LogAttrs(ctx, slog.LevelWarn, "adapter rejected task",
			slog.String("task_id", taskID),
			slog.String("node_id", nodeID),
		)
		return fmt.Errorf("adapter rejected task %s", taskID)
	}

	internalllogging.LogAttrs(ctx, slog.LevelInfo, "task dispatched to adapter",
		slog.String("task_id", taskID),
		slog.String("node_id", nodeID),
		slog.String("external_reference_id", receipt.ExternalReferenceID),
	)

	if err := s.orchestrator.AdvanceState(ctx, taskID, contractsstate.TaskStateInProgress.String()); err != nil {
		return fmt.Errorf("advance task %s to in_progress: %w", taskID, err)
	}

	updatedTask, err := s.orchestrator.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task %s after state advance: %w", taskID, err)
	}
	sourceNodeID := updatedTask.OwnerNodeID
	updatedTask.OwnerNodeID = nodeID
	if err := s.orchestrator.SaveTask(ctx, updatedTask); err != nil {
		return fmt.Errorf("save task %s after owner update: %w", taskID, err)
	}
	if sourceNodeID != "" && sourceNodeID != nodeID {
		handoffRecord := internalhandoff.BuildHandoffRecord(internalhandoff.BuildInput{
			TaskID:       updatedTask.TaskID,
			SourceNodeID: sourceNodeID,
			TargetNodeID: nodeID,
			RoutingHint:  "dispatch",
			TaskContext: map[string]any{
				"goal": updatedTask.TaskContext.Goal,
			},
			Constraints: map[string]any{
				"task_type": updatedTask.TaskType,
			},
			IterationIndex: 1,
		})
		if s.store != nil {
			if err := s.store.SaveHandoff(ctx, handoffRecord); err != nil {
				return fmt.Errorf("save handoff for task %s: %w", taskID, err)
			}
		}
	}

	now := time.Now().UTC()
	event := contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", now.UnixNano()),
		TraceID:   updatedTask.TraceID,
		TaskID:    updatedTask.TaskID,
		EventType: contractsevents.EventTaskDispatched,
		EventTime: now,
		Payload: map[string]any{
			"owner_node_id": updatedTask.OwnerNodeID,
			"external_reference_id": receipt.ExternalReferenceID,
		},
		Actor: updatedTask.OwnerNodeID,
	}
	if err := s.orchestrator.AppendEvent(ctx, event); err != nil {
		return fmt.Errorf("append dispatch event for task %s: %w", taskID, err)
	}
	return s.bus.Publish(ctx, "task", event)
}

func (s *Service) DeliverResult(ctx context.Context, taskID string, result contractsruntime.TaskResult) error {
	if s.store == nil {
		return fmt.Errorf("handoff store is required to deliver result")
	}
	handoffs, err := s.store.ListHandoffsForTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to list handoffs for task %s: %w", taskID, err)
	}
	if len(handoffs) == 0 {
		return fmt.Errorf("no handoff found for task %s", taskID)
	}
	handoff := handoffs[len(handoffs)-1]
	adapter, err := s.registry.AdapterForNode(handoff.SourceNodeID)
	if err != nil {
		return fmt.Errorf("adapter for source node %s: %w", handoff.SourceNodeID, err)
	}

	internalllogging.LogAttrs(ctx, slog.LevelInfo, "delivering result to source node",
		slog.String("task_id", taskID),
		slog.String("source_node_id", handoff.SourceNodeID),
		slog.String("result_type", result.ResultType),
	)

	receipt, err := adapter.SubmitTask(ctx, internaladapters.TaskPayload{
		"task_id":     taskID,
		"result_type": result.ResultType,
		"summary":     result.Summary,
		"outputs":     result.Outputs,
		"error_info":  result.ErrorInfo,
	})
	if err != nil {
		return fmt.Errorf("submit result delivery for task %s: %w", taskID, err)
	}
	if !receipt.Accepted {
		internalllogging.LogAttrs(ctx, slog.LevelWarn, "adapter rejected result delivery",
			slog.String("task_id", taskID),
			slog.String("source_node_id", handoff.SourceNodeID),
		)
		return fmt.Errorf("adapter rejected result delivery for task %s", taskID)
	}

	internalllogging.LogAttrs(ctx, slog.LevelInfo, "result delivered to source node",
		slog.String("task_id", taskID),
		slog.String("source_node_id", handoff.SourceNodeID),
	)

	return nil
}
