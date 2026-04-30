package resolver

import (
	"context"
	"errors"
	"testing"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	"ec-framework/ec_framework/runtime_go/internal/discovery"
)

type compileTimeService struct{}

func (compileTimeService) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return "node-1", nil
}
func (compileTimeService) ResolveTarget(context.Context, ResolveInput) (ResolutionResult, error) {
	return ResolutionResult{NodeID: "node-1"}, nil
}

func TestServiceUsesTaskContextContract(t *testing.T) {
	var service Service = compileTimeService{}
	_, _ = service.Resolve(context.Background(), contractsruntime.TaskContext{})
}

type stubDiscoveryService struct {
	nodes  []contractsnode.NodeRecord
	agents []discovery.AgentCandidate
}

func (s stubDiscoveryService) FindByCapability(context.Context, string) ([]contractsnode.NodeRecord, error) {
	return s.nodes, nil
}

func (s stubDiscoveryService) FindHealthy(context.Context) ([]contractsnode.NodeRecord, error) {
	return s.nodes, nil
}

func (s stubDiscoveryService) FindByCompany(context.Context, string) ([]contractsnode.NodeRecord, error) {
	return s.nodes, nil
}

func (s stubDiscoveryService) FindAgentCandidates(context.Context, string, string) ([]discovery.AgentCandidate, error) {
	return s.agents, nil
}

func TestStoreBackedResolverReturnsNodeMatchingCapabilityKind(t *testing.T) {
	service := NewDiscoveryBackedService(stubDiscoveryService{
		nodes: []contractsnode.NodeRecord{
			{
				NodeID:      "node-exec-1",
				CompanyID:   "company-1",
				HealthState: "healthy",
				CapabilityProfile: contractsnode.CapabilityProfile{
					CapabilityID:   "cap-exec",
					CapabilityKind: "execution",
				},
			},
			{
				NodeID:      "node-conv-1",
				CompanyID:   "company-1",
				HealthState: "healthy",
				CapabilityProfile: contractsnode.CapabilityProfile{
					CapabilityID:   "cap-conv",
					CapabilityKind: "conversation",
				},
			},
		},
	})

	nodeID, err := service.Resolve(context.Background(), contractsruntime.TaskContext{
		InputPayload: map[string]any{"requires_execution": true},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if nodeID != "node-exec-1" {
		t.Fatalf("expected node-exec-1 for execution capability, got %q", nodeID)
	}
}

func TestStoreBackedResolverReturnsConversationNodeByDefault(t *testing.T) {
	service := NewDiscoveryBackedService(stubDiscoveryService{
		nodes: []contractsnode.NodeRecord{
			{
				NodeID:      "node-exec-1",
				CompanyID:   "company-1",
				HealthState: "healthy",
				CapabilityProfile: contractsnode.CapabilityProfile{
					CapabilityID:   "cap-exec",
					CapabilityKind: "execution",
				},
			},
			{
				NodeID:      "node-conv-1",
				CompanyID:   "company-1",
				HealthState: "healthy",
				CapabilityProfile: contractsnode.CapabilityProfile{
					CapabilityID:   "cap-conv",
					CapabilityKind: "conversation",
				},
			},
		},
	})

	nodeID, err := service.Resolve(context.Background(), contractsruntime.TaskContext{
		InputPayload: map[string]any{"requires_execution": false},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if nodeID != "node-conv-1" {
		t.Fatalf("expected node-conv-1 for conversation capability, got %q", nodeID)
	}
}

func TestStoreBackedResolverFallsBackToCapabilityID(t *testing.T) {
	service := NewDiscoveryBackedService(stubDiscoveryService{
		nodes: []contractsnode.NodeRecord{
			{
				NodeID:      "node-1",
				CompanyID:   "company-1",
				HealthState: "healthy",
				CapabilityProfile: contractsnode.CapabilityProfile{
					CapabilityID:   "cap-1",
					CapabilityKind: "other",
				},
			},
		},
	})

	nodeID, err := service.Resolve(context.Background(), contractsruntime.TaskContext{
		Constraints: map[string]string{
			"capability_id": "cap-1",
		},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if nodeID != "node-1" {
		t.Fatalf("expected node-1 from capability_id fallback, got %q", nodeID)
	}
}

func TestStoreBackedResolverReturnsErrorWhenNoNodeMatchesCapabilityKind(t *testing.T) {
	service := NewDiscoveryBackedService(stubDiscoveryService{nodes: nil})

	_, err := service.Resolve(context.Background(), contractsruntime.TaskContext{})
	if err == nil {
		t.Fatal("expected Resolve to return error when no node matches capability kind")
	}
}

func TestResolverFailsWhenRequestedTargetAgentIsMissing(t *testing.T) {
	disco := stubDiscoveryService{
		nodes: []contractsnode.NodeRecord{{
			NodeID:          "openclaw-node",
			CompanyID:       "company-a",
			HealthState:     "healthy",
			LifecycleState:  "active",
			DepartmentScope: []string{"code-review"},
		}},
		agents: []discovery.AgentCandidate{{
			NodeID:     "openclaw-node",
			AgentID:    "reviewer-alpha",
			Targetable: true,
		}},
	}
	service := NewDiscoveryBackedService(disco)

	input := ResolveInput{
		CompanyID:     "company-a",
		DepartmentID:  "code-review",
		TargetNodeID:  "openclaw-node",
		TargetAgentID: "missing-agent",
	}
	_, err := service.ResolveTarget(context.Background(), input)
	if err == nil {
		t.Fatal("expected explicit resolution failure for missing target agent")
	}
	if !errors.Is(err, ErrTargetAgentNotFound) {
		t.Fatalf("expected ErrTargetAgentNotFound, got %v", err)
	}
}

func TestResolverReturnsExactAgentCandidate(t *testing.T) {
	disco := stubDiscoveryService{
		nodes: []contractsnode.NodeRecord{{
			NodeID:          "openclaw-node",
			CompanyID:       "company-a",
			HealthState:     "healthy",
			LifecycleState:  "active",
			DepartmentScope: []string{"code-review"},
		}},
		agents: []discovery.AgentCandidate{{
			NodeID:     "openclaw-node",
			AgentID:    "reviewer-alpha",
			Targetable: true,
		}},
	}
	service := NewDiscoveryBackedService(disco)

	input := ResolveInput{
		CompanyID:     "company-a",
		DepartmentID:  "code-review",
		TargetNodeID:  "openclaw-node",
		TargetAgentID: "reviewer-alpha",
	}
	result, err := service.ResolveTarget(context.Background(), input)
	if err != nil {
		t.Fatalf("ResolveTarget returned error: %v", err)
	}
	if result.NodeID != "openclaw-node" {
		t.Fatalf("expected node ID 'openclaw-node', got %q", result.NodeID)
	}
	if result.AgentID != "reviewer-alpha" {
		t.Fatalf("expected agent ID 'reviewer-alpha', got %q", result.AgentID)
	}
}
