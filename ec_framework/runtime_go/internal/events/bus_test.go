package events

import (
	"context"
	"testing"
	"time"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type compileTimeBus struct{}

func (compileTimeBus) Publish(context.Context, string, contractsruntime.TaskEvent) error { return nil }
func (compileTimeBus) Subscribe(context.Context, string) (<-chan contractsruntime.TaskEvent, error) {
	return nil, nil
}

func TestBusUsesTaskEventContract(t *testing.T) {
	var bus Bus = compileTimeBus{}
	_ = bus.Publish(context.Background(), "task", contractsruntime.TaskEvent{})
}

func TestMemoryBusPublishesToSubscribers(t *testing.T) {
	bus := NewMemoryBus()
	ctx := context.Background()

	ch, err := bus.Subscribe(ctx, "task")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	event := contractsruntime.TaskEvent{TaskID: "task-1", EventType: "task_accepted"}
	if err := bus.Publish(ctx, "task", event); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}

	select {
	case received := <-ch:
		if received.TaskID != event.TaskID {
			t.Fatalf("expected task id %q, got %q", event.TaskID, received.TaskID)
		}
	case <-time.After(time.Second):
		t.Fatal("expected published event to reach subscriber")
	}
}

func TestMemoryBusPublishesToMultipleSubscribers(t *testing.T) {
	bus := NewMemoryBus()
	ctx := context.Background()

	first, err := bus.Subscribe(ctx, "task")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}
	second, err := bus.Subscribe(ctx, "task")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	event := contractsruntime.TaskEvent{TaskID: "task-2", EventType: "task_completed"}
	if err := bus.Publish(ctx, "task", event); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}

	for _, ch := range []<-chan contractsruntime.TaskEvent{first, second} {
		select {
		case received := <-ch:
			if received.TaskID != event.TaskID {
				t.Fatalf("expected task id %q, got %q", event.TaskID, received.TaskID)
			}
		case <-time.After(time.Second):
			t.Fatal("expected published event to reach all subscribers")
		}
	}
}

func TestMemoryBusPublishDoesNotBlockOnSlowSubscriber(t *testing.T) {
	bus := NewMemoryBus()
	ctx := context.Background()

	slowSubscriber, err := bus.Subscribe(ctx, "task")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}
	fastSubscriber, err := bus.Subscribe(ctx, "task")
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}

	firstEvent := contractsruntime.TaskEvent{TaskID: "task-1", EventType: "task_accepted"}
	if err := bus.Publish(ctx, "task", firstEvent); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}
	<-fastSubscriber

	done := make(chan struct{})
	go func() {
		_ = bus.Publish(ctx, "task", contractsruntime.TaskEvent{TaskID: "task-2", EventType: "task_completed"})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected publish not to block on slow subscriber")
	}

	<-slowSubscriber
	select {
	case received := <-fastSubscriber:
		if received.TaskID != "task-2" {
			t.Fatalf("expected fast subscriber to receive second event, got %q", received.TaskID)
		}
	case <-time.After(time.Second):
		t.Fatal("expected fast subscriber to receive second event")
	}

	_ = slowSubscriber
}
