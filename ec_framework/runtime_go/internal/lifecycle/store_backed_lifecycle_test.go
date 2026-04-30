package lifecycle

import (
	"context"
	"testing"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	"ec-framework/ec_framework/runtime_go/internal/testutil"
)

func makeNodeWithState(nodeID, state string) contractsnode.NodeRecord {
	return contractsnode.NodeRecord{
		NodeID:         nodeID,
		CompanyID:      "company-1",
		NodeKind:       "agent",
		AdapterType:    "hermes",
		DisplayName:    "Test Node",
		LifecycleState: state,
		HealthState:    "healthy",
	}
}

func setupManager() (*StoreBackedLifecycleManager, internalstore.StateStore) {
	store := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedLifecycleManager(store, nil)
	return manager, store
}

// --- Join tests ---

func TestJoinRegistersNewNodeAsActive(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-new",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "New Node",
	}

	if err := manager.Join(ctx, node); err != nil {
		t.Fatalf("Join returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-new")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleActive) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleActive, stored.LifecycleState)
	}
}

func TestJoinTransitionsRegisteredNodeThroughJoiningToActive(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleRegistered))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Join(ctx, node); err != nil {
		t.Fatalf("Join returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleActive) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleActive, stored.LifecycleState)
	}
}

func TestJoinRejectsLeftState(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-left", string(contractsnode.NodeLifecycleLeft))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Join(ctx, node)
	if err == nil {
		t.Fatal("expected error when joining a node in left state, got nil")
	}
}

func TestJoinRejectsRetiredState(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-retired", string(contractsnode.NodeLifecycleRetired))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Join(ctx, node)
	if err == nil {
		t.Fatal("expected error when joining a retired node, got nil")
	}
}

// --- Leave tests ---

func TestLeaveTransitionsDrainingThroughLeavingToLeft(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Leave(ctx, "node-1"); err != nil {
		t.Fatalf("Leave returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleLeft) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleLeft, stored.LifecycleState)
	}
}

func TestLeaveTransitionsActiveThroughDrainingLeavingToLeft(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Leave(ctx, "node-1"); err != nil {
		t.Fatalf("Leave returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleLeft) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleLeft, stored.LifecycleState)
	}
}

func TestLeaveRejectsAlreadyLeft(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-left", string(contractsnode.NodeLifecycleLeft))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Leave(ctx, "node-left")
	if err == nil {
		t.Fatal("expected error when leaving a node already in left state, got nil")
	}
}

func TestLeaveRejectsReplaced(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-replaced", string(contractsnode.NodeLifecycleReplaced))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Leave(ctx, "node-replaced")
	if err == nil {
		t.Fatal("expected error when leaving a replaced node, got nil")
	}
}

// --- Drain tests ---

func TestDrainTransitionsActiveToDraining(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Drain(ctx, "node-1"); err != nil {
		t.Fatalf("Drain returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleDraining) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleDraining, stored.LifecycleState)
	}
}

func TestDrainTransitionsJoiningToDraining(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleJoining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Drain(ctx, "node-1"); err != nil {
		t.Fatalf("Drain returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleDraining) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleDraining, stored.LifecycleState)
	}
}

func TestDrainRejectsTerminalStates(t *testing.T) {
	states := []contractsnode.NodeLifecycleState{
		contractsnode.NodeLifecycleLeft,
		contractsnode.NodeLifecycleReplaced,
		contractsnode.NodeLifecycleRetired,
	}

	for _, state := range states {
		manager, store := setupManager()
		ctx := context.Background()

		node := makeNodeWithState("node-1", string(state))
		if err := store.SaveNode(ctx, node); err != nil {
			t.Fatalf("SaveNode returned error: %v", err)
		}

		err := manager.Drain(ctx, "node-1")
		if err == nil {
			t.Fatalf("expected error when draining from %s, got nil", state)
		}
	}
}

// --- Replace tests ---

func TestReplaceTransitionsActiveToReplacedAndActivatesReplacement(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	replacementNode := makeNodeWithState("node-2", string(contractsnode.NodeLifecycleRegistered))

	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}
	if err := store.SaveNode(ctx, replacementNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Replace(ctx, "node-1", "node-2"); err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}

	storedCurrent, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedCurrent.LifecycleState != string(contractsnode.NodeLifecycleReplaced) {
		t.Fatalf("expected current node lifecycle_state %q, got %q", contractsnode.NodeLifecycleReplaced, storedCurrent.LifecycleState)
	}

	storedReplacement, err := store.GetNode(ctx, "node-2")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedReplacement.LifecycleState != string(contractsnode.NodeLifecycleActive) {
		t.Fatalf("expected replacement node lifecycle_state %q, got %q", contractsnode.NodeLifecycleActive, storedReplacement.LifecycleState)
	}
}

func TestReplaceTransitionsDrainingToReplaced(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	replacementNode := makeNodeWithState("node-2", string(contractsnode.NodeLifecycleRegistered))

	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}
	if err := store.SaveNode(ctx, replacementNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Replace(ctx, "node-1", "node-2"); err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}

	storedCurrent, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedCurrent.LifecycleState != string(contractsnode.NodeLifecycleReplaced) {
		t.Fatalf("expected current node lifecycle_state %q, got %q", contractsnode.NodeLifecycleReplaced, storedCurrent.LifecycleState)
	}
}

func TestReplaceRejectsTerminalStates(t *testing.T) {
	states := []contractsnode.NodeLifecycleState{
		contractsnode.NodeLifecycleLeft,
		contractsnode.NodeLifecycleReplaced,
		contractsnode.NodeLifecycleRetired,
	}

	for _, state := range states {
		manager, store := setupManager()
		ctx := context.Background()

		currentNode := makeNodeWithState("node-1", string(state))
		replacementNode := makeNodeWithState("node-2", string(contractsnode.NodeLifecycleRegistered))

		if err := store.SaveNode(ctx, currentNode); err != nil {
			t.Fatalf("SaveNode returned error: %v", err)
		}
		if err := store.SaveNode(ctx, replacementNode); err != nil {
			t.Fatalf("SaveNode returned error: %v", err)
		}

		err := manager.Replace(ctx, "node-1", "node-2")
		if err == nil {
			t.Fatalf("expected error when replacing from %s, got nil", state)
		}
	}
}

func TestReplaceFailsIfReplacementNotFound(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Replace(ctx, "node-1", "node-nonexistent")
	if err == nil {
		t.Fatal("expected error when replacement node not found, got nil")
	}

	// Current node should still be replaced (the replacement activation is the part that fails).
	storedCurrent, _ := store.GetNode(ctx, "node-1")
	if storedCurrent.LifecycleState != string(contractsnode.NodeLifecycleReplaced) {
		t.Fatalf("expected current node to be replaced, got %q", storedCurrent.LifecycleState)
	}
}

// --- Retire tests ---

func TestRetireTransitionsRegisteredToRetired(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleRegistered))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Retire(ctx, "node-1"); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleRetired) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleRetired, stored.LifecycleState)
	}
}

func TestRetireTransitionsActiveToRetired(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Retire(ctx, "node-1"); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleRetired) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleRetired, stored.LifecycleState)
	}
}

func TestRetireTransitionsDrainingToRetired(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Retire(ctx, "node-1"); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleRetired) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleRetired, stored.LifecycleState)
	}
}

func TestRetireRejectsAlreadyRetired(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleRetired))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Retire(ctx, "node-1")
	if err == nil {
		t.Fatal("expected error when retiring an already-retired node, got nil")
	}
}

// --- UpdateState tests ---

func TestUpdateStateTransitionsActiveToDraining(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleDraining); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleDraining) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleDraining, stored.LifecycleState)
	}
}

func TestUpdateStateRejectsInvalidTransition(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleJoining)
	if err == nil {
		t.Fatal("expected error for invalid transition active -> joining, got nil")
	}
}

func TestUpdateStateRejectsTerminalToActive(t *testing.T) {
	terminalStates := []contractsnode.NodeLifecycleState{
		contractsnode.NodeLifecycleLeft,
		contractsnode.NodeLifecycleReplaced,
		contractsnode.NodeLifecycleRetired,
	}

	for _, state := range terminalStates {
		manager, store := setupManager()
		ctx := context.Background()

		node := makeNodeWithState("node-1", string(state))
		if err := store.SaveNode(ctx, node); err != nil {
			t.Fatalf("SaveNode returned error: %v", err)
		}

		err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleActive)
		if err == nil {
			t.Fatalf("expected error for invalid transition %s -> active, got nil", state)
		}
	}
}

// --- Node not found tests ---

func TestDrainReturnsErrorForUnknownNode(t *testing.T) {
	manager, _ := setupManager()
	ctx := context.Background()

	err := manager.Drain(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error when draining nonexistent node, got nil")
	}
}

func TestLeaveReturnsErrorForUnknownNode(t *testing.T) {
	manager, _ := setupManager()
	ctx := context.Background()

	err := manager.Leave(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error when leaving nonexistent node, got nil")
	}
}

func TestRetireReturnsErrorForUnknownNode(t *testing.T) {
	manager, _ := setupManager()
	ctx := context.Background()

	err := manager.Retire(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error when retiring nonexistent node, got nil")
	}
}

func TestReplaceReturnsErrorForUnknownCurrentNode(t *testing.T) {
	manager, _ := setupManager()
	ctx := context.Background()

	err := manager.Replace(ctx, "nonexistent", "node-2")
	if err == nil {
		t.Fatal("expected error when replacing nonexistent node, got nil")
	}
}

func TestUpdateStateReturnsErrorForUnknownNode(t *testing.T) {
	manager, _ := setupManager()
	ctx := context.Background()

	err := manager.UpdateState(ctx, "nonexistent", contractsnode.NodeLifecycleActive)
	if err == nil {
		t.Fatal("expected error when updating state for nonexistent node, got nil")
	}
}

// --- Complete state machine transition coverage ---

func TestAllValidTransitions(t *testing.T) {
	validTransitions := []struct {
		from contractsnode.NodeLifecycleState
		to   contractsnode.NodeLifecycleState
	}{
		{contractsnode.NodeLifecycleRegistered, contractsnode.NodeLifecycleJoining},
		{contractsnode.NodeLifecycleRegistered, contractsnode.NodeLifecycleRetired},
		{contractsnode.NodeLifecycleJoining, contractsnode.NodeLifecycleActive},
		{contractsnode.NodeLifecycleJoining, contractsnode.NodeLifecycleDraining},
		{contractsnode.NodeLifecycleJoining, contractsnode.NodeLifecycleRetired},
		{contractsnode.NodeLifecycleActive, contractsnode.NodeLifecycleDraining},
		{contractsnode.NodeLifecycleActive, contractsnode.NodeLifecycleReplaced},
		{contractsnode.NodeLifecycleActive, contractsnode.NodeLifecycleRetired},
		{contractsnode.NodeLifecycleDraining, contractsnode.NodeLifecycleLeaving},
		{contractsnode.NodeLifecycleDraining, contractsnode.NodeLifecycleReplaced},
		{contractsnode.NodeLifecycleDraining, contractsnode.NodeLifecycleRetired},
		{contractsnode.NodeLifecycleLeaving, contractsnode.NodeLifecycleLeft},
	}

	for _, tc := range validTransitions {
		t.Run(string(tc.from)+"_to_"+string(tc.to), func(t *testing.T) {
			store := internalstore.NewMemoryStateStore()
			ctx := context.Background()

			node := makeNodeWithState("node-1", string(tc.from))
			if err := store.SaveNode(ctx, node); err != nil {
				t.Fatalf("SaveNode returned error: %v", err)
			}
			mgr := NewStoreBackedLifecycleManager(store, nil)

			err := mgr.UpdateState(ctx, "node-1", tc.to)
			if err != nil {
				t.Fatalf("expected valid transition %s -> %s, got error: %v", tc.from, tc.to, err)
			}

			stored, _ := store.GetNode(ctx, "node-1")
			if stored.LifecycleState != string(tc.to) {
				t.Fatalf("expected state %q, got %q", tc.to, stored.LifecycleState)
			}
		})
	}
}

func TestAllInvalidTerminalTransitions(t *testing.T) {
	terminalStates := []contractsnode.NodeLifecycleState{
		contractsnode.NodeLifecycleLeft,
		contractsnode.NodeLifecycleReplaced,
		contractsnode.NodeLifecycleRetired,
	}
	targetStates := []contractsnode.NodeLifecycleState{
		contractsnode.NodeLifecycleRegistered,
		contractsnode.NodeLifecycleJoining,
		contractsnode.NodeLifecycleActive,
		contractsnode.NodeLifecycleDraining,
		contractsnode.NodeLifecycleLeaving,
	}

	for _, terminal := range terminalStates {
		for _, target := range targetStates {
			name := string(terminal) + "_to_" + string(target)
			t.Run(name, func(t *testing.T) {
				store := internalstore.NewMemoryStateStore()
				ctx := context.Background()

				node := makeNodeWithState("node-1", string(terminal))
				if err := store.SaveNode(ctx, node); err != nil {
					t.Fatalf("SaveNode returned error: %v", err)
				}
				mgr := NewStoreBackedLifecycleManager(store, nil)

				err := mgr.UpdateState(ctx, "node-1", target)
				if err == nil {
					t.Fatalf("expected invalid transition %s -> %s to be rejected, got nil", terminal, target)
				}
			})
		}
	}
}


func TestStoreBackedLifecycleManagerEmitsEventOnJoin(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-new",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "New Node",
	}

	if err := manager.Join(ctx, node); err != nil {
		t.Fatalf("Join returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after Join, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeJoined {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeJoined, evt.EventType)
	}
	if evt.NodeID != "node-new" {
		t.Fatalf("expected node_id %q, got %q", "node-new", evt.NodeID)
	}
}

// --- Event emission tests ---

func TestEmitsEventOnLeave(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Leave(ctx, "node-1"); err != nil {
		t.Fatalf("Leave returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after Leave, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeLeft {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeLeft, evt.EventType)
	}
	if evt.NodeID != "node-1" {
		t.Fatalf("expected node_id %q, got %q", "node-1", evt.NodeID)
	}
}

func TestEmitsEventOnDrain(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Drain(ctx, "node-1"); err != nil {
		t.Fatalf("Drain returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after Drain, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeDraining {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeDraining, evt.EventType)
	}
}

func TestEmitsEventOnRetire(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Retire(ctx, "node-1"); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after Retire, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeRetired {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeRetired, evt.EventType)
	}
}

func TestEmitsEventOnReplace(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	replacementNode := makeNodeWithState("node-2", string(contractsnode.NodeLifecycleRegistered))
	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}
	if err := store.SaveNode(ctx, replacementNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Replace(ctx, "node-1", "node-2"); err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after Replace, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeReplaced {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeReplaced, evt.EventType)
	}
}

func TestEmitsEventOnUpdateStateToActive(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleJoining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleActive); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeJoined {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeJoined, evt.EventType)
	}
}

func TestEmitsEventOnUpdateStateToDraining(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleDraining); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeDraining {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeDraining, evt.EventType)
	}
}

func TestEmitsEventOnUpdateStateToReplaced(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleReplaced); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeReplaced {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeReplaced, evt.EventType)
	}
}

func TestEmitsEventOnUpdateStateToLeft(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleLeaving))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleLeft); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeLeft {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeLeft, evt.EventType)
	}
}

func TestEmitsEventOnUpdateStateToRetired(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleRetired); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeRetired {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeRetired, evt.EventType)
	}
}

// --- UpdateState default branch (joining/leaving states emit no event) ---

func TestUpdateStateJoiningEmitsNoEvent(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleRegistered))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleJoining); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	if mockAppender.EventCount() != 0 {
		t.Fatalf("expected 0 events for joining state, got %d", mockAppender.EventCount())
	}

	// Verify state was still updated
	stored, _ := store.GetNode(ctx, "node-1")
	if stored.LifecycleState != string(contractsnode.NodeLifecycleJoining) {
		t.Fatalf("expected state %q, got %q", contractsnode.NodeLifecycleJoining, stored.LifecycleState)
	}
}

func TestUpdateStateLeavingEmitsNoEvent(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateState(ctx, "node-1", contractsnode.NodeLifecycleLeaving); err != nil {
		t.Fatalf("UpdateState returned error: %v", err)
	}

	if mockAppender.EventCount() != 0 {
		t.Fatalf("expected 0 events for leaving state, got %d", mockAppender.EventCount())
	}

	stored, _ := store.GetNode(ctx, "node-1")
	if stored.LifecycleState != string(contractsnode.NodeLifecycleLeaving) {
		t.Fatalf("expected state %q, got %q", contractsnode.NodeLifecycleLeaving, stored.LifecycleState)
	}
}

// --- Join with empty lifecycle state ---

func TestJoinTransitionsEmptyStateNodeToActive(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	// Save a node with empty lifecycle state (simulates a partially initialized record)
	node := makeNodeWithState("node-1", "")
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Join(ctx, node); err != nil {
		t.Fatalf("Join returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleActive) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleActive, stored.LifecycleState)
	}
}

// --- Replace with non-registered replacement node ---

func TestReplaceActivatesNonRegisteredReplacementNode(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	// Replacement is in joining state (not registered, not empty)
	replacementNode := makeNodeWithState("node-2", string(contractsnode.NodeLifecycleJoining))

	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}
	if err := store.SaveNode(ctx, replacementNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Replace(ctx, "node-1", "node-2"); err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}

	storedReplacement, err := store.GetNode(ctx, "node-2")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedReplacement.LifecycleState != string(contractsnode.NodeLifecycleActive) {
		t.Fatalf("expected replacement lifecycle_state %q, got %q", contractsnode.NodeLifecycleActive, storedReplacement.LifecycleState)
	}
}

func TestReplaceRejectsReplacementInTerminalState(t *testing.T) {
	terminalStates := []contractsnode.NodeLifecycleState{
		contractsnode.NodeLifecycleLeft,
		contractsnode.NodeLifecycleReplaced,
		contractsnode.NodeLifecycleRetired,
	}

	for _, state := range terminalStates {
		t.Run(string(state), func(t *testing.T) {
			store := internalstore.NewMemoryStateStore()
			manager := NewStoreBackedLifecycleManager(store, nil)
			ctx := context.Background()

			currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
			replacementNode := makeNodeWithState("node-2", string(state))

			if err := store.SaveNode(ctx, currentNode); err != nil {
				t.Fatalf("SaveNode returned error: %v", err)
			}
			if err := store.SaveNode(ctx, replacementNode); err != nil {
				t.Fatalf("SaveNode returned error: %v", err)
			}

			err := manager.Replace(ctx, "node-1", "node-2")
			if err == nil {
				t.Fatalf("expected error when replacement is in %s state, got nil", state)
			}
		})
	}
}

func TestReplaceWithEmptyStateReplacement(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	// Replacement has empty lifecycle state
	replacementNode := makeNodeWithState("node-2", "")

	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}
	if err := store.SaveNode(ctx, replacementNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Replace(ctx, "node-1", "node-2"); err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}

	storedReplacement, err := store.GetNode(ctx, "node-2")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedReplacement.LifecycleState != string(contractsnode.NodeLifecycleActive) {
		t.Fatalf("expected replacement lifecycle_state %q, got %q", contractsnode.NodeLifecycleActive, storedReplacement.LifecycleState)
	}
}

// --- Nil event appender does not panic ---

func TestNilEventAppenderDoesNotPanicOnJoin(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedLifecycleManager(store, nil)
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-new",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "New Node",
	}

	if err := manager.Join(ctx, node); err != nil {
		t.Fatalf("Join returned error: %v", err)
	}
}

func TestNilEventAppenderDoesNotPanicOnLeave(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedLifecycleManager(store, nil)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Leave(ctx, "node-1"); err != nil {
		t.Fatalf("Leave returned error: %v", err)
	}
}

func TestNilEventAppenderDoesNotPanicOnDrain(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedLifecycleManager(store, nil)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Drain(ctx, "node-1"); err != nil {
		t.Fatalf("Drain returned error: %v", err)
	}
}

func TestNilEventAppenderDoesNotPanicOnRetire(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedLifecycleManager(store, nil)
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Retire(ctx, "node-1"); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}
}

func TestNilEventAppenderDoesNotPanicOnReplace(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedLifecycleManager(store, nil)
	ctx := context.Background()

	currentNode := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleActive))
	replacementNode := makeNodeWithState("node-2", string(contractsnode.NodeLifecycleRegistered))
	if err := store.SaveNode(ctx, currentNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}
	if err := store.SaveNode(ctx, replacementNode); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Replace(ctx, "node-1", "node-2"); err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}
}

// --- Leave from joining state ---

func TestLeaveTransitionsJoiningThroughDrainingLeavingToLeft(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleJoining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Leave(ctx, "node-1"); err != nil {
		t.Fatalf("Leave returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleLeft) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleLeft, stored.LifecycleState)
	}
}

// --- Retire from joining state ---

func TestRetireTransitionsJoiningToRetired(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleJoining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.Retire(ctx, "node-1"); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}

	stored, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if stored.LifecycleState != string(contractsnode.NodeLifecycleRetired) {
		t.Fatalf("expected lifecycle_state %q, got %q", contractsnode.NodeLifecycleRetired, stored.LifecycleState)
	}
}

// --- Event payload contains node_id ---

func TestEmittedEventContainsNodeIDInPayload(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedLifecycleManager(store, mockAppender)
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-payload",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Payload Test Node",
	}

	if err := manager.Join(ctx, node); err != nil {
		t.Fatalf("Join returned error: %v", err)
	}

	evt := mockAppender.LastEvent()
	if evt.Payload == nil {
		t.Fatal("expected non-nil payload")
	}
	if evt.Payload["node_id"] != "node-payload" {
		t.Errorf("payload node_id = %v, want %q", evt.Payload["node_id"], "node-payload")
	}
	if evt.Actor != "node-payload" {
		t.Errorf("actor = %q, want %q", evt.Actor, "node-payload")
	}
}

// --- Join with existing active node (re-join) ---

func TestJoinRejectsReplacedState(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleReplaced))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Join(ctx, node)
	if err == nil {
		t.Fatal("expected error when joining a replaced node, got nil")
	}
}

// --- Drain from already draining state ---

func TestDrainRejectsAlreadyDraining(t *testing.T) {
	manager, store := setupManager()
	ctx := context.Background()

	node := makeNodeWithState("node-1", string(contractsnode.NodeLifecycleDraining))
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.Drain(ctx, "node-1")
	if err == nil {
		t.Fatal("expected error when draining an already draining node, got nil")
	}
}
