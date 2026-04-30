package events

import (
	"context"
	"sync"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type MemoryBus struct {
	mu          sync.RWMutex
	subscribers map[string][]chan contractsruntime.TaskEvent
}

func NewMemoryBus() *MemoryBus {
	return &MemoryBus{subscribers: map[string][]chan contractsruntime.TaskEvent{}}
}

func (b *MemoryBus) Publish(_ context.Context, topic string, event contractsruntime.TaskEvent) error {
	b.mu.RLock()
	subscribers := append([]chan contractsruntime.TaskEvent(nil), b.subscribers[topic]...)
	b.mu.RUnlock()

	for _, subscriber := range subscribers {
		select {
		case subscriber <- event:
		default:
		}
	}
	return nil
}

func (b *MemoryBus) Subscribe(_ context.Context, topic string) (<-chan contractsruntime.TaskEvent, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan contractsruntime.TaskEvent, 1)
	b.subscribers[topic] = append(b.subscribers[topic], ch)
	return ch, nil
}
