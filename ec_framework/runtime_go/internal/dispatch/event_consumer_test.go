package dispatch

import (
	"context"
	"testing"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
)

type trackingEventOrchestrator struct {
	taskID    string
	eventType string
	payload   map[string]any
	actor     string
	calls     int
}

func (o *trackingEventOrchestrator) CreateTask(context.Context, contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, nil
}
func (o *trackingEventOrchestrator) SaveTask(context.Context, contractsruntime.RuntimeTask) error { return nil }
func (o *trackingEventOrchestrator) AdvanceState(context.Context, string, string) error { return nil }
func (o *trackingEventOrchestrator) AppendEvent(context.Context, contractsruntime.TaskEvent) error { return nil }
func (o *trackingEventOrchestrator) ApplySupplementalInput(context.Context, string, map[string]any) error {
	return nil
}
func (o *trackingEventOrchestrator) RecordAdapterEvent(_ context.Context, taskID string, eventType string, payload map[string]any, actor string) error {
	o.calls++
	o.taskID = taskID
	o.eventType = eventType
	o.payload = payload
	o.actor = actor
	return nil
}
func (o *trackingEventOrchestrator) RecordTaskResult(context.Context, string, contractsruntime.TaskResult, string) error {
	return nil
}
func (o *trackingEventOrchestrator) CancelTask(context.Context, string) error { return nil }
func (o *trackingEventOrchestrator) GetTask(context.Context, string) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, nil
}

func TestAdapterEventConsumerForwardsPartialOutput(t *testing.T) {
	adapter := &subscriptionAdapter{
		events: make(chan map[string]any, 1),
	}
	orchestrator := &trackingEventOrchestrator{}
	consumer := NewAdapterEventConsumer(orchestrator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := consumer.ConsumeNodeEvents(ctx, "node-1", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	adapter.events <- map[string]any{
		"task_id":    "task-1",
		"event_type": contractsevents.EventPartialOutput,
		"payload":    map[string]any{"text": "chunk"},
	}

	deadline := time.After(time.Second)
	for orchestrator.calls == 0 {
		select {
		case <-deadline:
			t.Fatal("expected adapter event to be forwarded")
		default:
		}
	}

	if orchestrator.taskID != "task-1" {
		t.Fatalf("expected task id %q, got %q", "task-1", orchestrator.taskID)
	}
	if orchestrator.eventType != contractsevents.EventPartialOutput {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventPartialOutput, orchestrator.eventType)
	}
	if orchestrator.payload["text"] != "chunk" {
		t.Fatalf("expected payload text %q, got %#v", "chunk", orchestrator.payload["text"])
	}
	if orchestrator.actor != "node-1" {
		t.Fatalf("expected actor %q, got %q", "node-1", orchestrator.actor)
	}
}

func TestAdapterEventConsumerForwardsInputRequired(t *testing.T) {
	adapter := &subscriptionAdapter{
		events: make(chan map[string]any, 1),
	}
	orchestrator := &trackingEventOrchestrator{}
	consumer := NewAdapterEventConsumer(orchestrator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := consumer.ConsumeNodeEvents(ctx, "node-1", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	adapter.events <- map[string]any{
		"task_id":    "task-2",
		"event_type": contractsevents.EventInputRequired,
		"payload":    map[string]any{"question": "approve?"},
	}

	deadline := time.After(time.Second)
	for orchestrator.calls == 0 {
		select {
		case <-deadline:
			t.Fatal("expected input-required event to be forwarded")
		default:
		}
	}

	if orchestrator.taskID != "task-2" {
		t.Fatalf("expected task id %q, got %q", "task-2", orchestrator.taskID)
	}
	if orchestrator.eventType != contractsevents.EventInputRequired {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventInputRequired, orchestrator.eventType)
	}
	if orchestrator.payload["question"] != "approve?" {
		t.Fatalf("expected payload question %q, got %#v", "approve?", orchestrator.payload["question"])
	}
}

type subscriptionAdapter struct {
	events chan map[string]any
}

func (a *subscriptionAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (a *subscriptionAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (a *subscriptionAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{}, nil
}
func (a *subscriptionAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{}, nil
}
func (a *subscriptionAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{}, nil
}
func (a *subscriptionAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{}, nil
}
func (a *subscriptionAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return a.events, nil
}
