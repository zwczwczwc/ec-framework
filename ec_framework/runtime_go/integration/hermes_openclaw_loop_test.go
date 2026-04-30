package integration

import (
	"context"
	"testing"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internalhandoff "ec-framework/ec_framework/runtime_go/internal/handoff"
	"ec-framework/ec_framework/runtime_go/internal/dispatch"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func TestHermesRequestRoutesToOpenClawAndPersistsHandoff(t *testing.T) {
	result := runHermesOpenClawLoop(t)
	if result.ExecutedNodeID != "openclaw-node" {
		t.Fatalf("expected openclaw execution, got %q", result.ExecutedNodeID)
	}
	if result.FinalState != "completed" {
		t.Fatalf("expected completed, got %q", result.FinalState)
	}
	if result.HandoffTargetNodeID != "openclaw-node" {
		t.Fatalf("expected handoff target openclaw-node, got %q", result.HandoffTargetNodeID)
	}
}

func TestHermesRequestPersistsInputRequiredStateAfterOpenClawEvent(t *testing.T) {
	result := runHermesOpenClawInputRequiredLoop(t)
	if result.ExecutedNodeID != "openclaw-node" {
		t.Fatalf("expected openclaw execution, got %q", result.ExecutedNodeID)
	}
	if result.FinalState != "input-required" {
		t.Fatalf("expected input-required, got %q", result.FinalState)
	}
}

func TestOpenClawCompletionReturnsPayloadToHermes(t *testing.T) {
	result := runHermesOpenClawLoop(t)
	if result.ReturnedNodeID != "hermes-node" {
		t.Fatalf("expected return node hermes-node, got %q", result.ReturnedNodeID)
	}
	if result.ReturnedResultType != "completed" {
		t.Fatalf("expected returned result type completed, got %q", result.ReturnedResultType)
	}
}

func TestOpenClawInputRequiredReturnsPayloadToHermes(t *testing.T) {
	result := runHermesOpenClawInputRequiredLoop(t)
	if result.ReturnedNodeID != "hermes-node" {
		t.Fatalf("expected return node hermes-node, got %q", result.ReturnedNodeID)
	}
	if result.ReturnedResultType != "input_required" {
		t.Fatalf("expected returned result type input_required, got %q", result.ReturnedResultType)
	}
}

type LoopResult struct {
	ExecutedNodeID      string
	FinalState          string
	HandoffTargetNodeID string
	ReturnedNodeID      string
	ReturnedResultType  string
}

type returningHermesAdapter struct {
	returnedNodeID     string
	returnedResultType string
}

func (a *returningHermesAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (a *returningHermesAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (a *returningHermesAdapter) SubmitTask(_ context.Context, payload internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	a.returnedNodeID = "hermes-node"
	if resultType, ok := payload["result_type"].(string); ok {
		a.returnedResultType = resultType
	}
	return internaladapters.TaskSubmissionReceipt{Accepted: true}, nil
}
func (a *returningHermesAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{Accepted: true}, nil
}
func (a *returningHermesAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{Accepted: true}, nil
}
func (a *returningHermesAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{HealthState: "healthy"}, nil
}
func (a *returningHermesAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, nil
}

type routingResolver struct{}

func (routingResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return "openclaw-node", nil
}

func (routingResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{NodeID: "openclaw-node"}, nil
}

func runHermesOpenClawLoop(t *testing.T) LoopResult {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()
	openclaw := &eventingOpenClawAdapter{events: make(chan map[string]any, 8)}
	hermes := &returningHermesAdapter{}
	service := dispatch.NewService(orchestrator, routingResolver{}, dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{
		"openclaw-node": openclaw,
		"hermes-node":   hermes,
	}), bus, stateStore)
	consumer := dispatch.NewAdapterEventConsumer(orchestrator)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", openclaw); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	task := buildLoopTask()
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}
	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask returned error: %v", err)
	}
	handoff := internalhandoff.BuildHandoffRecord(internalhandoff.BuildInput{
		TaskID:         task.TaskID,
		SourceNodeID:   "hermes-node",
		TargetNodeID:   "openclaw-node",
		RoutingHint:    "requires_execution",
		TaskContext:    map[string]any{"goal": task.TaskContext.Goal},
		Constraints:    map[string]any{"requires_execution": true},
		IterationIndex: 1,
	})
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	openclaw.events <- map[string]any{
		"task_id":    task.TaskID,
		"event_type": contractsevents.EventPartialOutput,
		"payload":    map[string]any{"text": "running"},
	}
	waitForEventCount(t, stateStore, task.TaskID, 3)
	result := contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}
	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, result, "openclaw-node"); err != nil {
		t.Fatalf("RecordTaskResult returned error: %v", err)
	}
	if err := service.DeliverResult(ctx, task.TaskID, result); err != nil {
		t.Fatalf("DeliverResult returned error: %v", err)
	}
	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	handoff, err = stateStore.GetHandoff(ctx, "handoff-"+task.TaskID+"-1")
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	return LoopResult{ExecutedNodeID: storedTask.OwnerNodeID, FinalState: storedTask.CurrentState, HandoffTargetNodeID: handoff.TargetNodeID, ReturnedNodeID: hermes.returnedNodeID, ReturnedResultType: hermes.returnedResultType}
}

func runHermesOpenClawInputRequiredLoop(t *testing.T) LoopResult {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()
	openclaw := &eventingOpenClawAdapter{events: make(chan map[string]any, 8)}
	hermes := &returningHermesAdapter{}
	service := dispatch.NewService(orchestrator, routingResolver{}, dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{
		"openclaw-node": openclaw,
		"hermes-node":   hermes,
	}), bus, stateStore)
	consumer := dispatch.NewAdapterEventConsumer(orchestrator)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", openclaw); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	task := buildLoopTask()
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}
	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask returned error: %v", err)
	}
	handoff := internalhandoff.BuildHandoffRecord(internalhandoff.BuildInput{
		TaskID:         task.TaskID,
		SourceNodeID:   "hermes-node",
		TargetNodeID:   "openclaw-node",
		RoutingHint:    "requires_execution",
		TaskContext:    map[string]any{"goal": task.TaskContext.Goal},
		Constraints:    map[string]any{"requires_execution": true},
		IterationIndex: 1,
	})
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	openclaw.events <- map[string]any{
		"task_id":    task.TaskID,
		"event_type": contractsevents.EventInputRequired,
		"payload":    map[string]any{"question": "approve?"},
	}
	waitForEventCount(t, stateStore, task.TaskID, 3)
	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	state := storedTask.CurrentState
	if state == "input_required" {
		state = "input-required"
	}
	if err := service.DeliverResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "input_required", Summary: "need more info"}); err != nil {
		t.Fatalf("DeliverResult returned error: %v", err)
	}
	return LoopResult{ExecutedNodeID: storedTask.OwnerNodeID, FinalState: state, ReturnedNodeID: hermes.returnedNodeID, ReturnedResultType: hermes.returnedResultType}
}

func TestAgentTargetedHandoffReturnsOwnershipUpstream(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()
	ctx := context.Background()

	openclaw := &eventingOpenClawAdapter{events: make(chan map[string]any, 8)}
	hermes := &returningHermesAdapter{}
	service := dispatch.NewService(orchestrator, routingResolver{}, dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{
		"openclaw-node": openclaw,
		"hermes-node":   hermes,
	}), bus, stateStore)

	task := contractsruntime.RuntimeTask{
		TaskID:                   "task-owners-e2e",
		TraceID:                  "trace-e2e",
		OriginRequestID:          "req-e2e",
		TaskType:                 "task",
		CurrentState:             "created",
		CoordinationOwnerNodeID:  "hermes-node",
		CoordinationOwnerAgentID: "hermes-default",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "test ownership semantics",
			InputPayload: map[string]any{"text": "e2e test"},
		},
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask: %v", err)
	}

	handoff := internalhandoff.BuildHandoffRecord(internalhandoff.BuildInput{
		TaskID:         task.TaskID,
		SourceNodeID:   "hermes-node",
		TargetNodeID:   "openclaw-node",
		RoutingHint:    "requires_execution",
		TaskContext:    map[string]any{"goal": task.TaskContext.Goal},
		Constraints:    map[string]any{"requires_execution": true},
		IterationIndex: 1,
	})
	if err := stateStore.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff: %v", err)
	}

	// Set execution ownership to openclaw and current handoff
	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	storedTask.ExecutionOwnerNodeID = "openclaw-node"
	storedTask.ExecutionOwnerAgentID = "reviewer-alpha"
	storedTask.CurrentHandoffID = handoff.HandoffID
	if err := stateStore.SaveTask(ctx, storedTask); err != nil {
		t.Fatalf("SaveTask: %v", err)
	}

	result := contractsruntime.TaskResult{ResultType: "completed", Summary: "ownership e2e done"}
	if err := orchestrator.RecordTaskResult(ctx, task.TaskID, result, "openclaw-node"); err != nil {
		t.Fatalf("RecordTaskResult: %v", err)
	}

	updatedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}

	if updatedTask.ExecutionOwnerNodeID != "hermes-node" {
		t.Fatalf("expected execution ownership to return to hermes-node, got %s", updatedTask.ExecutionOwnerNodeID)
	}
	if updatedTask.CurrentHandoffID != "" {
		t.Fatalf("expected current_handoff_id to be cleared, got %s", updatedTask.CurrentHandoffID)
	}
	if updatedTask.CoordinationOwnerNodeID != "hermes-node" {
		t.Fatalf("expected coordination owner to remain hermes-node, got %s", updatedTask.CoordinationOwnerNodeID)
	}
}

func buildLoopTask() contractsruntime.RuntimeTask {
	return contractsruntime.RuntimeTask{
		TaskID:          "task-loop-1",
		TraceID:         "trace-loop-1",
		OriginRequestID: "req-loop-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "execute action",
			InputPayload: map[string]any{"requires_execution": true, "text": "collect logs"},
			Constraints:  map[string]string{"requires_execution": "true"},
		},
		CurrentState: "created",
	}
}
