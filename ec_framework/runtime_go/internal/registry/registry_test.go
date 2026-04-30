package registry

import (
	"context"
	"testing"
	"time"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type compileTimeRegistryService struct{}

func (compileTimeRegistryService) Register(context.Context, contractsnode.NodeRecord) error { return nil }
func (compileTimeRegistryService) Renew(context.Context, string) error { return nil }
func (compileTimeRegistryService) RenewWithCatalogVersion(context.Context, string, string) error { return nil }
func (compileTimeRegistryService) Deregister(context.Context, string) error { return nil }
func (compileTimeRegistryService) Get(context.Context, string) (contractsnode.NodeRecord, error) {
	return contractsnode.NodeRecord{}, nil
}
func (compileTimeRegistryService) List(context.Context) ([]contractsnode.NodeRecord, error) {
	return nil, nil
}

func TestServiceUsesNodeRecordContracts(t *testing.T) {
	var service Service = compileTimeRegistryService{}
	_, _ = service.Get(context.Background(), "node-1")
}

func TestStoreBackedRegistryRegistersAndListsNodes(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	service := NewStoreBackedService(stateStore)
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-1",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Hermes Node",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-1",
			CapabilityKind: "task-execution",
		},
		LifecycleState: "active",
		HealthState:    "healthy",
	}

	if err := service.Register(ctx, node); err != nil {
		t.Fatalf("Register returned error: %v", err)
	}

	storedNode, err := service.Get(ctx, node.NodeID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if storedNode.NodeID != node.NodeID {
		t.Fatalf("expected node id %q, got %q", node.NodeID, storedNode.NodeID)
	}

	nodes, err := service.List(ctx)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
}

func TestStoreBackedRegistryRenewWithCatalogVersion(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	service := NewStoreBackedService(stateStore)
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-1",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Hermes Node",
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := service.RenewWithCatalogVersion(ctx, node.NodeID, "v2"); err != nil {
		t.Fatalf("RenewWithCatalogVersion returned error: %v", err)
	}

	storedNode, err := stateStore.GetNode(ctx, node.NodeID)
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedNode.LastHeartbeatAt == nil {
		t.Fatal("expected LastHeartbeatAt to be populated")
	}
	if storedNode.AgentCatalogVersion != "v2" {
		t.Fatalf("expected AgentCatalogVersion 'v2', got %q", storedNode.AgentCatalogVersion)
	}
}

func TestStoreBackedRegistryRenewWithCatalogVersionUpdatesTimestamp(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	service := NewStoreBackedService(stateStore)
	ctx := context.Background()

	oldTime := time.Now().UTC().Add(-1 * time.Hour)
	node := contractsnode.NodeRecord{
		NodeID:              "node-2",
		CompanyID:           "company-1",
		NodeKind:            "agent",
		AdapterType:         "openclaw",
		DisplayName:         "OpenClaw Node",
		LastHeartbeatAt:     &oldTime,
		AgentCatalogVersion: "v1",
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := service.RenewWithCatalogVersion(ctx, node.NodeID, "v2"); err != nil {
		t.Fatalf("RenewWithCatalogVersion returned error: %v", err)
	}

	storedNode, err := stateStore.GetNode(ctx, node.NodeID)
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedNode.LastHeartbeatAt == nil || !storedNode.LastHeartbeatAt.After(oldTime) {
		t.Fatal("expected LastHeartbeatAt to be updated to recent time")
	}
	if storedNode.LastSeenAt == nil || !storedNode.LastSeenAt.After(oldTime) {
		t.Fatal("expected LastSeenAt to be updated to recent time")
	}
}

func TestStoreBackedRegistryRenewUpdatesHeartbeat(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	service := NewStoreBackedService(stateStore)
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-1",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Hermes Node",
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	if err := service.Renew(ctx, node.NodeID); err != nil {
		t.Fatalf("Renew returned error: %v", err)
	}

	storedNode, err := stateStore.GetNode(ctx, node.NodeID)
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if storedNode.LastHeartbeatAt == nil {
		t.Fatal("expected LastHeartbeatAt to be populated")
	}
	if storedNode.LastSeenAt == nil {
		t.Fatal("expected LastSeenAt to be populated")
	}
}
