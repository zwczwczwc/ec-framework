package health

import (
	"context"
	"testing"
	"time"

	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	"ec-framework/ec_framework/runtime_go/internal/testutil"
)

func newTestNode(id string, health string) contractsnode.NodeRecord {
	return contractsnode.NodeRecord{
		NodeID:       id,
		CompanyID:    "company-1",
		NodeKind:     "agent",
		AdapterType:  "hermes",
		DisplayName:  "Test Node",
		HealthState:  health,
	}
}

func TestStoreBackedHealthManagerImplementsInterface(t *testing.T) {
	var _ Manager = NewStoreBackedHealthManager(nil, nil)
}

func TestUpdateHealthTransitionsValidState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "healthy")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateHealth(ctx, "node-1", contractsnode.NodeHealthDegraded); err != nil {
		t.Fatalf("UpdateHealth returned error: %v", err)
	}

	got, err := manager.GetHealth(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetHealth returned error: %v", err)
	}
	if got != contractsnode.NodeHealthDegraded {
		t.Fatalf("expected health %q, got %q", contractsnode.NodeHealthDegraded, got)
	}
}

func TestUpdateHealthRejectsInvalidTransition(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "healthy")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.UpdateHealth(ctx, "node-1", contractsnode.NodeHealthHealthy)
	if err == nil {
		t.Fatal("expected error for self-transition healthy->healthy, got nil")
	}
}

func TestUpdateHealthFailsForMissingNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	err := manager.UpdateHealth(ctx, "nonexistent", contractsnode.NodeHealthDegraded)
	if err == nil {
		t.Fatal("expected error for missing node, got nil")
	}
}

func TestGetHealthReturnsCurrentState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "degraded")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	got, err := manager.GetHealth(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetHealth returned error: %v", err)
	}
	if got != contractsnode.NodeHealthDegraded {
		t.Fatalf("expected health %q, got %q", contractsnode.NodeHealthDegraded, got)
	}
}

func TestGetHealthReturnsUnknownForMissingNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	got, err := manager.GetHealth(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error for missing node, got nil")
	}
	if got != contractsnode.NodeHealthUnknown {
		t.Fatalf("expected health %q on error, got %q", contractsnode.NodeHealthUnknown, got)
	}
}

func TestRecordProbeUpdatesHealthAndLastSeenAt(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "healthy")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	before := time.Now().UTC()
	if err := manager.RecordProbe(ctx, "node-1", contractsnode.NodeHealthDegraded); err != nil {
		t.Fatalf("RecordProbe returned error: %v", err)
	}
	after := time.Now().UTC()

	storedNode, err := stateStore.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}

	if storedNode.HealthState != "degraded" {
		t.Fatalf("expected health_state %q, got %q", "degraded", storedNode.HealthState)
	}
	if storedNode.LastSeenAt == nil {
		t.Fatal("expected LastSeenAt to be populated")
	}
	if storedNode.LastSeenAt.Before(before) || storedNode.LastSeenAt.After(after) {
		t.Fatalf("expected LastSeenAt between %v and %v, got %v", before, after, storedNode.LastSeenAt)
	}
}

func TestRecordProbeRejectsInvalidTransition(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "isolated")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	err := manager.RecordProbe(ctx, "node-1", contractsnode.NodeHealthIsolated)
	if err == nil {
		t.Fatal("expected error for self-transition isolated->isolated, got nil")
	}
}

func TestRecordProbeFailsForMissingNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	err := manager.RecordProbe(ctx, "nonexistent", contractsnode.NodeHealthHealthy)
	if err == nil {
		t.Fatal("expected error for missing node, got nil")
	}
}

func TestMultipleTransitionsInSequence(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "unknown")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	sequence := []contractsnode.NodeHealthState{
		contractsnode.NodeHealthHealthy,
		contractsnode.NodeHealthDegraded,
		contractsnode.NodeHealthUnavailable,
		contractsnode.NodeHealthIsolated,
		contractsnode.NodeHealthDegraded,
		contractsnode.NodeHealthHealthy,
	}

	for _, target := range sequence {
		if err := manager.UpdateHealth(ctx, "node-1", target); err != nil {
			t.Fatalf("UpdateHealth to %q returned error: %v", target, err)
		}
		got, err := manager.GetHealth(ctx, "node-1")
		if err != nil {
			t.Fatalf("GetHealth returned error: %v", err)
		}
		if got != target {
			t.Fatalf("expected health %q, got %q", target, got)
		}
	}
}

func TestUpdateHealthDoesNotTouchLastSeenAt(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	manager := NewStoreBackedHealthManager(stateStore, nil)
	ctx := context.Background()

	node := newTestNode("node-1", "healthy")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateHealth(ctx, "node-1", contractsnode.NodeHealthDegraded); err != nil {
		t.Fatalf("UpdateHealth returned error: %v", err)
	}

	storedNode, err := stateStore.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedNode.LastSeenAt != nil {
		t.Fatal("expected LastSeenAt to remain nil after UpdateHealth, but it was set")
	}
}


func TestStoreBackedHealthManagerEmitsEventOnHealthChange(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mockAppender := testutil.NewMockEventAppender()
	manager := NewStoreBackedHealthManager(stateStore, mockAppender)
	ctx := context.Background()

	node := newTestNode("node-1", "healthy")
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := manager.UpdateHealth(ctx, "node-1", contractsnode.NodeHealthDegraded); err != nil {
		t.Fatalf("UpdateHealth returned error: %v", err)
	}

	if mockAppender.EventCount() != 1 {
		t.Fatalf("expected 1 event after UpdateHealth, got %d", mockAppender.EventCount())
	}
	evt := mockAppender.LastEvent()
	if evt.EventType != contractsevents.EventNodeHealthChanged {
		t.Fatalf("expected event type %q, got %q", contractsevents.EventNodeHealthChanged, evt.EventType)
	}
	if evt.NodeID != "node-1" {
		t.Fatalf("expected node_id %q, got %q", "node-1", evt.NodeID)
	}
}
