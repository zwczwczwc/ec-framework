package dispatch

import (
	"context"
	"fmt"
	"testing"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsstate "ec-framework/ec_framework/runtime_go/contracts/state"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

type stubResolver struct {
	nodeID string
}

func (r stubResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return r.nodeID, nil
}
func (r stubResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{NodeID: r.nodeID}, nil
}

type stubAdapter struct {
	payload            internaladapters.TaskPayload
	submitAccepted     bool
	hasSubmitAccepted  bool
	submitCalls        int
}

type stubNodeAwareAdapterRegistry struct {
	adapters map[string]internaladapters.Adapter
}

func (r stubNodeAwareAdapterRegistry) AdapterForNode(nodeID string) (internaladapters.Adapter, error) {
	adapter, ok := r.adapters[nodeID]
	if !ok {
		return nil, context.Canceled
	}
	return adapter, nil
}

func (a *stubAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (a *stubAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (a *stubAdapter) SubmitTask(_ context.Context, payload internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	a.submitCalls++
	a.payload = payload
	accepted := true
	if a.hasSubmitAccepted {
		accepted = a.submitAccepted
	}
	return internaladapters.TaskSubmissionReceipt{Accepted: accepted, ExternalReferenceID: "ext-1"}, nil
}
func (a *stubAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{}, nil
}
func (a *stubAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{}, nil
}
func (a *stubAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{}, nil
}
func (a *stubAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, nil
}

type stubAdapterRegistry struct {
	adapter internaladapters.Adapter
}

func (r stubAdapterRegistry) AdapterForNode(string) (internaladapters.Adapter, error) {
	return r.adapter, nil
}

func TestServiceDispatchesTaskToResolvedAdapter(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	resolver := stubResolver{nodeID: "node-1"}
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, resolver, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	eventsCh, err := bus.Subscribe(ctx, "task")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate task",
			InputPayload: map[string]any{"text": "hello"},
			Constraints:  map[string]string{"capability_id": "cap-1"},
		},
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateInProgress.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateInProgress.String(), storedTask.CurrentState)
	}
	if storedTask.OwnerNodeID != "node-1" {
		t.Fatalf("expected owner node id %q, got %q", "node-1", storedTask.OwnerNodeID)
	}
	if adapter.payload["goal"] != "delegate task" {
		t.Fatalf("expected adapter payload to include task goal")
	}
	if adapter.payload["text"] != "hello" {
		t.Fatalf("expected adapter payload to include input text")
	}

	select {
	case event := <-eventsCh:
		if event.TaskID != task.TaskID {
			t.Fatalf("expected task event for %q, got %q", task.TaskID, event.TaskID)
		}
		if event.EventType != contractsevents.EventTaskDispatched {
			t.Fatalf("expected event type %q, got %q", contractsevents.EventTaskDispatched, event.EventType)
		}
		if event.Actor != "node-1" {
			t.Fatalf("expected event actor %q, got %q", "node-1", event.Actor)
		}
		if event.Payload["owner_node_id"] != "node-1" {
			t.Fatalf("expected owner node id payload %q, got %#v", "node-1", event.Payload["owner_node_id"])
		}
		if event.Payload["external_reference_id"] != "ext-1" {
			t.Fatalf("expected external reference id payload %q, got %#v", "ext-1", event.Payload["external_reference_id"])
		}
	case <-time.After(time.Second):
		t.Fatal("expected dispatch event to be published")
	}

	_ = contractsnode.NodeRecord{}
	_ = internalresolver.Service(nil)
}

func TestDispatchPersistsDispatchLifecycleEvent(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	resolver := stubResolver{nodeID: "node-1"}
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, resolver, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate task",
			InputPayload: map[string]any{"text": "hello"},
		},
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask returned error: %v", err)
	}

	events, err := stateStore.QueryEvents(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 persisted task events, got %d", len(events))
	}
	if events[0].EventType != contractsevents.EventTaskAccepted {
		t.Fatalf("expected first persisted event type %q, got %q", contractsevents.EventTaskAccepted, events[0].EventType)
	}
	if events[1].EventType != contractsevents.EventTaskDispatched {
		t.Fatalf("expected second persisted event type %q, got %q", contractsevents.EventTaskDispatched, events[1].EventType)
	}
	if events[1].Actor != "node-1" {
		t.Fatalf("expected persisted dispatch actor %q, got %q", "node-1", events[1].Actor)
	}
}

func TestDispatchTaskReturnsErrorWhenAdapterRejectsTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	resolver := stubResolver{nodeID: "node-1"}
	adapter := &stubAdapter{submitAccepted: false, hasSubmitAccepted: true}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, resolver, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate task",
			InputPayload: map[string]any{"text": "hello"},
		},
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err == nil {
		t.Fatal("expected DispatchTask to return adapter rejection error")
	}

	storedTask, err := stateStore.GetTask(ctx, task.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if storedTask.CurrentState != contractsstate.TaskStateCreated.String() {
		t.Fatalf("expected current state %q, got %q", contractsstate.TaskStateCreated.String(), storedTask.CurrentState)
	}
}

func TestDispatchTaskRejectsInvalidStateBeforeAdapterSubmission(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	resolver := stubResolver{nodeID: "node-1"}
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, resolver, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate task",
			InputPayload: map[string]any{"text": "hello"},
		},
		CurrentState: contractsstate.TaskStateCompleted.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err == nil {
		t.Fatal("expected DispatchTask to reject invalid task state")
	}
	if adapter.submitCalls != 0 {
		t.Fatalf("expected adapter SubmitTask not to be called, got %d", adapter.submitCalls)
	}
}

func TestMapAdapterRegistryReturnsRegisteredAdapter(t *testing.T) {
	adapter := &stubAdapter{}
	registry := NewMapAdapterRegistry(map[string]internaladapters.Adapter{
		"node-1": adapter,
	})

	resolved, err := registry.AdapterForNode("node-1")
	if err != nil {
		t.Fatalf("AdapterForNode returned error: %v", err)
	}
	if resolved != adapter {
		t.Fatal("expected adapter registry to return the registered adapter")
	}
}

func TestDeliverResultRoutesCompletedTaskBackToOriginNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	openclawAdapter := &stubAdapter{}
	hermesAdapter := &stubAdapter{}
	registry := stubNodeAwareAdapterRegistry{adapters: map[string]internaladapters.Adapter{
		"openclaw-node": openclawAdapter,
		"hermes-node":   hermesAdapter,
	}}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "openclaw-node"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate task",
			InputPayload: map[string]any{"text": "hello"},
		},
		CurrentState: "completed",
		OwnerNodeID:  "openclaw-node",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}
	if err := stateStore.SaveHandoff(ctx, contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-1-1",
		ParentTaskID: task.TaskID,
		SourceNodeID: "hermes-node",
		TargetNodeID: "openclaw-node",
		HandoffState: "submitted",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	if err := service.DeliverResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}); err != nil {
		t.Fatalf("DeliverResult returned error: %v", err)
	}
	if hermesAdapter.submitCalls != 1 {
		t.Fatalf("expected Hermes adapter SubmitTask once, got %d", hermesAdapter.submitCalls)
	}
	if hermesAdapter.payload["result_type"] != "completed" {
		t.Fatalf("expected completed result_type, got %#v", hermesAdapter.payload["result_type"])
	}
}

func TestDeliverResultUsesLatestHandoffForMultiIterationTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	nodeAAdapter := &stubAdapter{}
	nodeBAdapter := &stubAdapter{}
	nodeCAdapter := &stubAdapter{}
	registry := stubNodeAwareAdapterRegistry{adapters: map[string]internaladapters.Adapter{
		"node-a": nodeAAdapter,
		"node-b": nodeBAdapter,
		"node-c": nodeCAdapter,
	}}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-b"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-2",
		TraceID:         "trace-2",
		OriginRequestID: "req-2",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal: "multi-iteration task",
		},
		CurrentState: "completed",
		OwnerNodeID:  "node-c",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	// Iteration 1: node-a -> node-b
	if err := stateStore.SaveHandoff(ctx, contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-2-1",
		ParentTaskID: task.TaskID,
		SourceNodeID: "node-a",
		TargetNodeID: "node-b",
		HandoffState: "completed",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	// Iteration 2: node-b -> node-c (most recent)
	if err := stateStore.SaveHandoff(ctx, contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-2-2",
		ParentTaskID: task.TaskID,
		SourceNodeID: "node-b",
		TargetNodeID: "node-c",
		HandoffState: "submitted",
		CreatedAt:    now.Add(time.Second),
	}); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	if err := service.DeliverResult(ctx, task.TaskID, contractsruntime.TaskResult{ResultType: "completed", Summary: "done"}); err != nil {
		t.Fatalf("DeliverResult returned error: %v", err)
	}

	// The latest handoff source is node-b, so nodeBAdapter should receive the result
	if nodeAAdapter.submitCalls != 0 {
		t.Fatalf("expected node-a adapter SubmitTask not to be called, got %d", nodeAAdapter.submitCalls)
	}
	if nodeBAdapter.submitCalls != 1 {
		t.Fatalf("expected node-b adapter SubmitTask once, got %d", nodeBAdapter.submitCalls)
	}
	if nodeCAdapter.submitCalls != 0 {
		t.Fatalf("expected node-c adapter SubmitTask not to be called, got %d", nodeCAdapter.submitCalls)
	}
	if nodeBAdapter.payload["result_type"] != "completed" {
		t.Fatalf("expected completed result_type, got %#v", nodeBAdapter.payload["result_type"])
	}
}

func TestDeliverResultReturnsErrorWhenNoHandoffsExist(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, stateStore)
	ctx := context.Background()

	err := service.DeliverResult(ctx, "task-no-handoff", contractsruntime.TaskResult{ResultType: "completed", Summary: "done"})
	if err == nil {
		t.Fatal("expected DeliverResult to return error when no handoffs exist")
	}
	if adapter.submitCalls != 0 {
		t.Fatalf("expected adapter SubmitTask not to be called, got %d", adapter.submitCalls)
	}
}

func TestDeliverResultReturnsErrorWhenStoreIsNil(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, nil)
	ctx := context.Background()

	err := service.DeliverResult(ctx, "task-1", contractsruntime.TaskResult{ResultType: "completed", Summary: "done"})
	if err == nil {
		t.Fatal("expected DeliverResult to return error when store is nil")
	}
}

func TestDeliverResultReturnsErrorWhenAdapterRejectsResult(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	rejectingAdapter := &stubAdapter{submitAccepted: false, hasSubmitAccepted: true}
	registry := stubNodeAwareAdapterRegistry{adapters: map[string]internaladapters.Adapter{
		"node-1": rejectingAdapter,
	}}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-2"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "completed",
		OwnerNodeID:  "node-2",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}
	if err := stateStore.SaveHandoff(ctx, contractshandoff.HandoffRecord{
		HandoffID:    "handoff-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-1",
		TargetNodeID: "node-2",
		HandoffState: "submitted",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	err := service.DeliverResult(ctx, "task-1", contractsruntime.TaskResult{ResultType: "completed", Summary: "done"})
	if err == nil {
		t.Fatal("expected DeliverResult to return error when adapter rejects result")
	}
}

func TestDispatchTaskReturnsErrorWhenResolverFails(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()

	resolver := stubErrorResolver{err: fmt.Errorf("resolution failed")}
	service := NewService(orchestrator, resolver, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		TaskType:     "task",
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err == nil {
		t.Fatal("expected DispatchTask to return error when resolver fails")
	}
}

func TestDispatchTaskReturnsErrorWhenAdapterFails(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubErrorAdapter{err: fmt.Errorf("adapter unavailable")}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		TaskType:     "task",
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err == nil {
		t.Fatal("expected DispatchTask to return error when adapter fails")
	}
}

func TestDispatchTaskReturnsErrorWhenAdapterRegistryFails(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	registry := stubNodeAwareAdapterRegistry{adapters: map[string]internaladapters.Adapter{}}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		TaskType:     "task",
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err == nil {
		t.Fatal("expected DispatchTask to return error when adapter registry has no adapter")
	}
}

func TestDispatchTaskReturnsErrorForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, stateStore)
	ctx := context.Background()

	if err := service.DispatchTask(ctx, "nonexistent"); err == nil {
		t.Fatal("expected DispatchTask to return error for missing task")
	}
}

func TestMapAdapterRegistryReturnsErrorForMissingNode(t *testing.T) {
	registry := NewMapAdapterRegistry(map[string]internaladapters.Adapter{})

	_, err := registry.AdapterForNode("nonexistent")
	if err == nil {
		t.Fatal("expected AdapterForNode to return error for missing node")
	}
}

func TestDispatchPropagatesTargetAgentID(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-agent-1",
		TraceID:         "trace-agent-1",
		OriginRequestID: "req-agent-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate to specific agent",
			InputPayload: map[string]any{"text": "hello", "target_agent_id": "py-runner"},
		},
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask returned error: %v", err)
	}

	if adapter.payload["target_agent_id"] != "py-runner" {
		t.Fatalf("expected target_agent_id py-runner in payload, got %v", adapter.payload["target_agent_id"])
	}
}

func TestDispatchWorksWithoutTargetAgentID(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	adapter := &stubAdapter{}
	registry := stubAdapterRegistry{adapter: adapter}
	bus := internalevents.NewMemoryBus()
	service := NewService(orchestrator, stubResolver{nodeID: "node-1"}, registry, bus, stateStore)
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-no-agent-1",
		TraceID:         "trace-no-agent-1",
		OriginRequestID: "req-no-agent-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "delegate without agent hint",
			InputPayload: map[string]any{"text": "hello"},
		},
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := orchestrator.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	if err := service.DispatchTask(ctx, task.TaskID); err != nil {
		t.Fatalf("DispatchTask returned error: %v", err)
	}

	if _, exists := adapter.payload["target_agent_id"]; exists {
		t.Fatal("expected no target_agent_id in payload when not provided")
	}
}

// stubErrorResolver always returns an error.
type stubErrorResolver struct {
	err error
}

func (r stubErrorResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return "", r.err
}
func (r stubErrorResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{}, r.err
}

// stubErrorAdapter always returns an error on SubmitTask.
type stubErrorAdapter struct {
	err error
}

func (stubErrorAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (stubErrorAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (a *stubErrorAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{}, a.err
}
func (stubErrorAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{}, nil
}
func (stubErrorAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{}, nil
}
func (stubErrorAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{}, nil
}
func (stubErrorAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, nil
}

func TestAdapterEventConsumerReturnsErrorOnSubscribeFailure(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	consumer := NewAdapterEventConsumer(orchestrator)

	adapter := &stubSubscribeErrorAdapter{}
	err := consumer.ConsumeNodeEvents(context.Background(), "node-1", adapter)
	if err == nil {
		t.Fatal("expected ConsumeNodeEvents to return error when SubscribeEvents fails")
	}
}

func TestAdapterEventConsumerProcessesEvents(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	consumer := NewAdapterEventConsumer(orchestrator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	eventsCh := make(chan map[string]any, 1)
	adapter := &stubSubscribeChannelAdapter{ch: eventsCh}

	if err := consumer.ConsumeNodeEvents(ctx, "node-1", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "in-progress",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	eventsCh <- map[string]any{
		"task_id":    "task-1",
		"event_type": "partial_output",
		"payload":    map[string]any{"text": "partial"},
	}

	// Give the goroutine time to process
	time.Sleep(50 * time.Millisecond)

	events, err := stateStore.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) < 1 {
		t.Fatal("expected at least 1 event to be recorded")
	}
}

func TestAdapterEventConsumerSkipsEventsWithMissingFields(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	consumer := NewAdapterEventConsumer(orchestrator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	eventsCh := make(chan map[string]any, 2)
	adapter := &stubSubscribeChannelAdapter{ch: eventsCh}

	if err := consumer.ConsumeNodeEvents(ctx, "node-1", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	// Send event with missing task_id
	eventsCh <- map[string]any{
		"event_type": "partial_output",
	}
	// Send event with missing event_type
	eventsCh <- map[string]any{
		"task_id": "task-1",
	}

	time.Sleep(50 * time.Millisecond)

	// No events should be recorded for invalid messages
	events, err := stateStore.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0 events for invalid messages, got %d", len(events))
	}
}

func TestAdapterEventConsumerStopsOnClosedChannel(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	consumer := NewAdapterEventConsumer(orchestrator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	eventsCh := make(chan map[string]any)
	adapter := &stubSubscribeChannelAdapter{ch: eventsCh}

	if err := consumer.ConsumeNodeEvents(ctx, "node-1", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	// Close the channel - consumer should stop gracefully
	close(eventsCh)

	time.Sleep(50 * time.Millisecond)
	// No panic means success
}

func TestAdapterEventConsumerStopsOnContextCancel(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	consumer := NewAdapterEventConsumer(orchestrator)

	ctx, cancel := context.WithCancel(context.Background())

	eventsCh := make(chan map[string]any)
	adapter := &stubSubscribeChannelAdapter{ch: eventsCh}

	if err := consumer.ConsumeNodeEvents(ctx, "node-1", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	cancel()
	time.Sleep(50 * time.Millisecond)
	// No panic means success
}

// stubSubscribeErrorAdapter returns an error from SubscribeEvents.
type stubSubscribeErrorAdapter struct{}

func (stubSubscribeErrorAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (stubSubscribeErrorAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (stubSubscribeErrorAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{}, nil
}
func (stubSubscribeErrorAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{}, nil
}
func (stubSubscribeErrorAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{}, nil
}
func (stubSubscribeErrorAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{}, nil
}
func (stubSubscribeErrorAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, fmt.Errorf("subscription not supported")
}

// stubSubscribeChannelAdapter returns a pre-configured channel from SubscribeEvents.
type stubSubscribeChannelAdapter struct {
	ch chan map[string]any
}

func (stubSubscribeChannelAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (stubSubscribeChannelAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (stubSubscribeChannelAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{}, nil
}
func (stubSubscribeChannelAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{}, nil
}
func (stubSubscribeChannelAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{}, nil
}
func (stubSubscribeChannelAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{}, nil
}
func (a *stubSubscribeChannelAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return a.ch, nil
}
