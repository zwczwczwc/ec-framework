package testutil

import (
	"context"
	"sync"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

// MockEventAppender records events for test assertions.
type MockEventAppender struct {
	mu     sync.Mutex
	Events []contractsruntime.TaskEvent
}

func NewMockEventAppender() *MockEventAppender {
	return &MockEventAppender{}
}

func (m *MockEventAppender) AppendEvent(_ context.Context, event contractsruntime.TaskEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Events = append(m.Events, event)
	return nil
}

func (m *MockEventAppender) LastEvent() contractsruntime.TaskEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.Events) == 0 {
		return contractsruntime.TaskEvent{}
	}
	return m.Events[len(m.Events)-1]
}

func (m *MockEventAppender) EventCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.Events)
}
