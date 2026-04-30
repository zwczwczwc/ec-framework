package discovery

import (
	"context"
	"testing"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type compileTimeDiscoveryService struct{}

func (compileTimeDiscoveryService) FindByCapability(context.Context, string) ([]contractsnode.NodeRecord, error) {
	return nil, nil
}
func (compileTimeDiscoveryService) FindHealthy(context.Context) ([]contractsnode.NodeRecord, error) {
	return nil, nil
}
func (compileTimeDiscoveryService) FindByCompany(context.Context, string) ([]contractsnode.NodeRecord, error) {
	return nil, nil
}
func (compileTimeDiscoveryService) FindAgentCandidates(context.Context, string, string) ([]AgentCandidate, error) {
	return nil, nil
}

func TestServiceUsesNodeRecordContracts(t *testing.T) {
	var service Service = compileTimeDiscoveryService{}
	_, _ = service.FindHealthy(context.Background())
}

func TestStoreBackedDiscoveryFindsHealthyNodesByCapability(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	service := NewStoreBackedService(store)
	ctx := context.Background()

	healthyNode := contractsnode.NodeRecord{
		NodeID:      "node-1",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Healthy Node",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-1",
			CapabilityKind: "task-execution",
		},
		LifecycleState: "active",
		HealthState:    "healthy",
	}
	unhealthyNode := contractsnode.NodeRecord{
		NodeID:      "node-2",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Unhealthy Node",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-1",
			CapabilityKind: "task-execution",
		},
		LifecycleState: "active",
		HealthState:    "unhealthy",
	}
	otherCapabilityNode := contractsnode.NodeRecord{
		NodeID:      "node-3",
		CompanyID:   "company-2",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Other Capability Node",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-2",
			CapabilityKind: "handoff",
		},
		LifecycleState: "active",
		HealthState:    "healthy",
	}

	for _, node := range []contractsnode.NodeRecord{healthyNode, unhealthyNode, otherCapabilityNode} {
		if err := store.SaveNode(ctx, node); err != nil {
			t.Fatalf("SaveNode returned error: %v", err)
		}
	}

	healthyNodes, err := service.FindHealthy(ctx)
	if err != nil {
		t.Fatalf("FindHealthy returned error: %v", err)
	}
	if len(healthyNodes) != 2 {
		t.Fatalf("expected 2 healthy nodes, got %d", len(healthyNodes))
	}

	capabilityNodes, err := service.FindByCapability(ctx, "cap-1")
	if err != nil {
		t.Fatalf("FindByCapability returned error: %v", err)
	}
	if len(capabilityNodes) != 2 {
		t.Fatalf("expected 2 capability-matched nodes, got %d", len(capabilityNodes))
	}

	companyNodes, err := service.FindByCompany(ctx, "company-1")
	if err != nil {
		t.Fatalf("FindByCompany returned error: %v", err)
	}
	if len(companyNodes) != 2 {
		t.Fatalf("expected 2 company-matched nodes, got %d", len(companyNodes))
	}
}

func TestDiscoveryFindsAgentCandidatesWhenNodeAndAgentDepartmentsMatch(t *testing.T) {
	ctx := context.Background()
	store := internalstore.NewMemoryStateStore()
	svc := NewStoreBackedService(store)

	node := contractsnode.NodeRecord{
		NodeID:          "openclaw-node",
		CompanyID:       "company-a",
		HealthState:     "healthy",
		LifecycleState:  "active",
		DepartmentScope: []string{"code-review", "analysis"},
	}
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode failed: %v", err)
	}
	if err := store.SaveNodeAgentCatalog(ctx, "openclaw-node", "v1", []contractsnode.AgentAdvertisement{{
		AgentID:         "reviewer-alpha",
		DepartmentScope: []string{"code-review"},
		Targetable:      true,
	}}); err != nil {
		t.Fatalf("SaveNodeAgentCatalog failed: %v", err)
	}

	candidates, err := svc.FindAgentCandidates(ctx, "company-a", "code-review")
	if err != nil {
		t.Fatalf("FindAgentCandidates failed: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(candidates))
	}
	if candidates[0].AgentID != "reviewer-alpha" {
		t.Fatalf("expected agent ID 'reviewer-alpha', got %q", candidates[0].AgentID)
	}
}

func TestDiscoveryExcludesAgentWhenNodeDepartmentMismatch(t *testing.T) {
	ctx := context.Background()
	store := internalstore.NewMemoryStateStore()
	svc := NewStoreBackedService(store)

	node := contractsnode.NodeRecord{
		NodeID:          "openclaw-node",
		CompanyID:       "company-a",
		HealthState:     "healthy",
		LifecycleState:  "active",
		DepartmentScope: []string{"analysis"},
	}
	store.SaveNode(ctx, node)
	store.SaveNodeAgentCatalog(ctx, "openclaw-node", "v1", []contractsnode.AgentAdvertisement{{
		AgentID:         "reviewer-alpha",
		DepartmentScope: []string{"code-review"},
		Targetable:      true,
	}})

	candidates, err := svc.FindAgentCandidates(ctx, "company-a", "code-review")
	if err != nil {
		t.Fatalf("FindAgentCandidates failed: %v", err)
	}
	if len(candidates) != 0 {
		t.Fatalf("expected 0 candidates for mismatched department, got %d", len(candidates))
	}
}

func TestDiscoveryExcludesAgentWhenAgentDepartmentMismatch(t *testing.T) {
	ctx := context.Background()
	store := internalstore.NewMemoryStateStore()
	svc := NewStoreBackedService(store)

	node := contractsnode.NodeRecord{
		NodeID:          "openclaw-node",
		CompanyID:       "company-a",
		HealthState:     "healthy",
		LifecycleState:  "active",
		DepartmentScope: []string{"code-review"},
	}
	store.SaveNode(ctx, node)
	store.SaveNodeAgentCatalog(ctx, "openclaw-node", "v1", []contractsnode.AgentAdvertisement{{
		AgentID:         "reviewer-alpha",
		DepartmentScope: []string{"analysis"},
		Targetable:      true,
	}})

	candidates, err := svc.FindAgentCandidates(ctx, "company-a", "code-review")
	if err != nil {
		t.Fatalf("FindAgentCandidates failed: %v", err)
	}
	if len(candidates) != 0 {
		t.Fatalf("expected 0 candidates for mismatched agent department, got %d", len(candidates))
	}
}

func TestDiscoveryFindAgentCandidatesEmptyWhenNoCatalog(t *testing.T) {
	ctx := context.Background()
	store := internalstore.NewMemoryStateStore()
	svc := NewStoreBackedService(store)

	node := contractsnode.NodeRecord{
		NodeID:          "node-no-catalog",
		CompanyID:       "company-a",
		HealthState:     "healthy",
		LifecycleState:  "active",
		DepartmentScope: []string{"code-review"},
	}
	store.SaveNode(ctx, node)

	candidates, err := svc.FindAgentCandidates(ctx, "company-a", "code-review")
	if err != nil {
		t.Fatalf("FindAgentCandidates failed: %v", err)
	}
	if len(candidates) != 0 {
		t.Fatalf("expected 0 candidates without catalog, got %d", len(candidates))
	}
}
