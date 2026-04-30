package lifecycle

import (
	"context"
	"fmt"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type StoreBackedLifecycleManager struct {
	store         internalstore.StateStore
	eventAppender EventAppender
}

func NewStoreBackedLifecycleManager(store internalstore.StateStore, eventAppender EventAppender) *StoreBackedLifecycleManager {
	return &StoreBackedLifecycleManager{store: store, eventAppender: eventAppender}
}

func (m *StoreBackedLifecycleManager) emitLifecycleEvent(ctx context.Context, nodeID string, eventType string) {
	if m.eventAppender == nil {
		return
	}
	event := contractsruntime.TaskEvent{
		EventID:   fmt.Sprintf("event-%d", time.Now().UTC().UnixNano()),
		NodeID:    nodeID,
		EventType: eventType,
		EventTime: time.Now().UTC(),
		Payload: map[string]any{
			"node_id": nodeID,
		},
		Actor: nodeID,
	}
	_ = m.eventAppender.AppendEvent(ctx, event)
}

func (m *StoreBackedLifecycleManager) Join(ctx context.Context, node contractsnode.NodeRecord) error {
	existing, err := m.store.GetNode(ctx, node.NodeID)
	if err != nil {
		// Node does not exist yet; register it directly as active.
		node.LifecycleState = string(contractsnode.NodeLifecycleActive)
		if err := m.store.SaveNode(ctx, node); err != nil {
			return fmt.Errorf("save node %s as active: %w", node.NodeID, err)
		}
		m.emitLifecycleEvent(ctx, node.NodeID, contractsevents.EventNodeJoined)
		return nil
	}

	current := contractsnode.NodeLifecycleState(existing.LifecycleState)
	if current == "" || current == contractsnode.NodeLifecycleRegistered {
		// Advance registered node through joining -> active.
		if current != "" && !current.CanTransitionTo(contractsnode.NodeLifecycleJoining) {
			return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleJoining)
		}
		existing.LifecycleState = string(contractsnode.NodeLifecycleJoining)
		if err := m.store.SaveNode(ctx, existing); err != nil {
			return fmt.Errorf("failed to save joining state: %w", err)
		}

		joining := contractsnode.NodeLifecycleJoining
		if !joining.CanTransitionTo(contractsnode.NodeLifecycleActive) {
			return fmt.Errorf("invalid lifecycle transition from %s to %s", joining, contractsnode.NodeLifecycleActive)
		}
		existing.LifecycleState = string(contractsnode.NodeLifecycleActive)
		if err := m.store.SaveNode(ctx, existing); err != nil {
			return fmt.Errorf("save node %s as active after joining: %w", existing.NodeID, err)
		}
		m.emitLifecycleEvent(ctx, node.NodeID, contractsevents.EventNodeJoined)
		return nil
	}

	// Node already exists with a non-trivial state; just transition to active.
	if !current.CanTransitionTo(contractsnode.NodeLifecycleActive) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleActive)
	}
	existing.LifecycleState = string(contractsnode.NodeLifecycleActive)
	if err := m.store.SaveNode(ctx, existing); err != nil {
		return fmt.Errorf("save node %s as active: %w", existing.NodeID, err)
	}
	m.emitLifecycleEvent(ctx, node.NodeID, contractsevents.EventNodeJoined)
	return nil
}

func (m *StoreBackedLifecycleManager) Leave(ctx context.Context, nodeID string) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %s: %w", nodeID, err)
	}

	current := contractsnode.NodeLifecycleState(node.LifecycleState)

	// If the node is not yet draining, first transition to draining.
	if current != contractsnode.NodeLifecycleDraining {
		if !current.CanTransitionTo(contractsnode.NodeLifecycleDraining) {
			return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleDraining)
		}
		node.LifecycleState = string(contractsnode.NodeLifecycleDraining)
		if err := m.store.SaveNode(ctx, node); err != nil {
			return fmt.Errorf("failed to save draining state: %w", err)
		}
		current = contractsnode.NodeLifecycleDraining
	}

	// draining -> leaving
	if !current.CanTransitionTo(contractsnode.NodeLifecycleLeaving) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleLeaving)
	}
	node.LifecycleState = string(contractsnode.NodeLifecycleLeaving)
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("failed to save leaving state: %w", err)
	}

	// leaving -> left
	if !contractsnode.NodeLifecycleLeaving.CanTransitionTo(contractsnode.NodeLifecycleLeft) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", contractsnode.NodeLifecycleLeaving, contractsnode.NodeLifecycleLeft)
	}
	node.LifecycleState = string(contractsnode.NodeLifecycleLeft)
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("save node %s as left: %w", nodeID, err)
	}

	m.emitLifecycleEvent(ctx, nodeID, contractsevents.EventNodeLeft)
	return nil
}

func (m *StoreBackedLifecycleManager) Drain(ctx context.Context, nodeID string) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %s: %w", nodeID, err)
	}

	current := contractsnode.NodeLifecycleState(node.LifecycleState)
	if !current.CanTransitionTo(contractsnode.NodeLifecycleDraining) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleDraining)
	}

	node.LifecycleState = string(contractsnode.NodeLifecycleDraining)
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("save node %s as draining: %w", nodeID, err)
	}

	m.emitLifecycleEvent(ctx, nodeID, contractsevents.EventNodeDraining)
	return nil
}

func (m *StoreBackedLifecycleManager) Replace(ctx context.Context, nodeID string, replacementNodeID string) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %s: %w", nodeID, err)
	}

	current := contractsnode.NodeLifecycleState(node.LifecycleState)
	if !current.CanTransitionTo(contractsnode.NodeLifecycleReplaced) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleReplaced)
	}

	node.LifecycleState = string(contractsnode.NodeLifecycleReplaced)
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("failed to save replaced state for node %s: %w", nodeID, err)
	}

	// Activate the replacement node.
	replacement, err := m.store.GetNode(ctx, replacementNodeID)
	if err != nil {
		return fmt.Errorf("failed to get replacement node %s: %w", replacementNodeID, err)
	}

	replacementCurrent := contractsnode.NodeLifecycleState(replacement.LifecycleState)
	if replacementCurrent == "" || replacementCurrent == contractsnode.NodeLifecycleRegistered {
		replacement.LifecycleState = string(contractsnode.NodeLifecycleActive)
		if err := m.store.SaveNode(ctx, replacement); err != nil {
			return fmt.Errorf("save replacement node %s as active: %w", replacementNodeID, err)
		}
		m.emitLifecycleEvent(ctx, nodeID, contractsevents.EventNodeReplaced)
		return nil
	}

	if !replacementCurrent.CanTransitionTo(contractsnode.NodeLifecycleActive) {
		return fmt.Errorf("invalid lifecycle transition for replacement node from %s to %s", replacementCurrent, contractsnode.NodeLifecycleActive)
	}
	replacement.LifecycleState = string(contractsnode.NodeLifecycleActive)
	if err := m.store.SaveNode(ctx, replacement); err != nil {
		return fmt.Errorf("save replacement node %s as active: %w", replacementNodeID, err)
	}

	m.emitLifecycleEvent(ctx, nodeID, contractsevents.EventNodeReplaced)
	return nil
}

func (m *StoreBackedLifecycleManager) Retire(ctx context.Context, nodeID string) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %s: %w", nodeID, err)
	}

	current := contractsnode.NodeLifecycleState(node.LifecycleState)
	if !current.CanTransitionTo(contractsnode.NodeLifecycleRetired) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", current, contractsnode.NodeLifecycleRetired)
	}

	node.LifecycleState = string(contractsnode.NodeLifecycleRetired)
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("save node %s as retired: %w", nodeID, err)
	}

	m.emitLifecycleEvent(ctx, nodeID, contractsevents.EventNodeRetired)
	return nil
}

func (m *StoreBackedLifecycleManager) UpdateState(ctx context.Context, nodeID string, state contractsnode.NodeLifecycleState) error {
	node, err := m.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("failed to get node %s: %w", nodeID, err)
	}

	current := contractsnode.NodeLifecycleState(node.LifecycleState)
	if !current.CanTransitionTo(state) {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", current, state)
	}

	node.LifecycleState = string(state)
	if err := m.store.SaveNode(ctx, node); err != nil {
		return fmt.Errorf("save node %s lifecycle state: %w", nodeID, err)
	}

	var eventType string
	switch state {
	case contractsnode.NodeLifecycleActive:
		eventType = contractsevents.EventNodeJoined
	case contractsnode.NodeLifecycleDraining:
		eventType = contractsevents.EventNodeDraining
	case contractsnode.NodeLifecycleReplaced:
		eventType = contractsevents.EventNodeReplaced
	case contractsnode.NodeLifecycleLeft:
		eventType = contractsevents.EventNodeLeft
	case contractsnode.NodeLifecycleRetired:
		eventType = contractsevents.EventNodeRetired
	default:
		return nil
	}
	m.emitLifecycleEvent(ctx, nodeID, eventType)
	return nil
}
