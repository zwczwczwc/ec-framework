package dispatch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internalllogging "ec-framework/ec_framework/runtime_go/internal/logging"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

type AdapterEventConsumer struct {
	orchestrator internaltasks.Orchestrator
	wg           sync.WaitGroup
	mu           sync.Mutex
	stopped      bool
}

func NewAdapterEventConsumer(orchestrator internaltasks.Orchestrator) *AdapterEventConsumer {
	return &AdapterEventConsumer{orchestrator: orchestrator}
}

func (c *AdapterEventConsumer) ConsumeNodeEvents(ctx context.Context, nodeID string, adapter internaladapters.Adapter) error {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return errors.New("adapter event consumer is stopped")
	}
	c.wg.Add(1)
	c.mu.Unlock()

	events, err := adapter.SubscribeEvents(ctx, internaladapters.SubscriptionConfig{Mode: "task"})
	if err != nil {
		c.wg.Done()
		return fmt.Errorf("subscribe events for node %s: %w", nodeID, err)
	}

	go func() {
		defer c.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-events:
				if !ok {
					return
				}
				taskID, _ := event["task_id"].(string)
				eventType, _ := event["event_type"].(string)
				payload, _ := event["payload"].(map[string]any)
				if taskID == "" || eventType == "" {
					internalllogging.LogAttrs(ctx, slog.LevelWarn, "adapter event consumer skipping event with missing fields",
						slog.String("node_id", nodeID),
						slog.String("task_id", taskID),
						slog.String("event_type", eventType),
					)
					continue
				}
				if err := c.orchestrator.RecordAdapterEvent(ctx, taskID, eventType, payload, nodeID); err != nil {
					internalllogging.LogAttrs(ctx, slog.LevelError, "adapter event consumer failed to record event",
						slog.String("error", err.Error()),
						slog.String("task_id", taskID),
						slog.String("node_id", nodeID),
						slog.String("event_type", eventType),
					)
				}
			}
		}
	}()

	return nil
}

func (c *AdapterEventConsumer) Stop() {
	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()
	c.wg.Wait()
}
