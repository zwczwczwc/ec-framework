package health

import (
	"context"
	"fmt"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type StoreBackedHealthManager struct {
	store         internalstore.StateStore
	eventAppender EventAppender
}

func NewStoreBackedHealthManager(store internalstore.StateStore, eventAppender EventAppender) *StoreBackedHealthManager {
	return &StoreBackedHealthManager{store: store, eventAppender: eventAppender}
}

func (m *StoreBackedHealthManager) emitHealthChangedEvent(ctx context.Context, nodeID string, previousState, newState contractsnode.NodeHealthState) {
	if m.eventAppender == nil {
		return
	}
	event := contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", time.Now().UTC().UnixNano()),
		NodeID:    nodeID,
		EventType: contractsevents.EventNodeHealthChanged,
		EventTime: time.Now().UTC(),
		Payload: map[string]any{
			"previous_health": string(previousState),
			"new_health":      string(newState),
		},
		Actor: nodeID,
	}
	_ = m.eventAppender.AppendEvent(ctx, event)
}

func (m *StoreBackedHealthManager) UpdateHealth(ctx context.Context, nodeID string, state contractsnode.NodeHealthState) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %q for health update: %w", nodeID, err)
	}

	current := contractsnode.NodeHealthState(node.HealthState)
	if !current.CanTransitionTo(state) {
		return fmt.Errorf("invalid health transition for node %q: %s -> %s", nodeID, current, state)
	}

	node.HealthState = state.String()
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("failed to save node %q after health update: %w", nodeID, err)
	}

	m.emitHealthChangedEvent(ctx, nodeID, current, state)
	return nil
}

func (m *StoreBackedHealthManager) GetHealth(ctx context.Context, nodeID string) (contractsnode.NodeHealthState, error) {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return contractsnode.NodeHealthUnknown, fmt.Errorf("failed to get node %q for health lookup: %w", nodeID, err)
	}
	return contractsnode.NodeHealthState(node.HealthState), nil
}

func (m *StoreBackedHealthManager) RecordProbe(ctx context.Context, nodeID string, state contractsnode.NodeHealthState) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %q for probe recording: %w", nodeID, err)
	}

	current := contractsnode.NodeHealthState(node.HealthState)
	if !current.CanTransitionTo(state) {
		return fmt.Errorf("invalid health transition for node %q: %s -> %s", nodeID, current, state)
	}

	node.HealthState = state.String()
	now := time.Now().UTC()
	node.LastSeenAt = &now

	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("failed to save node %q after probe recording: %w", nodeID, err)
	}

	m.emitHealthChangedEvent(ctx, nodeID, current, state)
	return nil
}
