package discovery

import (
	"context"
	"fmt"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type StoreBackedService struct {
	store internalstore.StateStore
}

func NewStoreBackedService(store internalstore.StateStore) *StoreBackedService {
	return &StoreBackedService{store: store}
}

func (s *StoreBackedService) FindByCapability(ctx context.Context, capabilityID string) ([]contractsnode.NodeRecord, error) {
	nodes, err := s.store.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nodes for capability %s: %w", capabilityID, err)
	}

	filtered := make([]contractsnode.NodeRecord, 0)
	for _, node := range nodes {
		if node.CapabilityProfile.CapabilityID == capabilityID {
			filtered = append(filtered, node)
		}
	}
	return filtered, nil
}

func (s *StoreBackedService) FindHealthy(ctx context.Context) ([]contractsnode.NodeRecord, error) {
	nodes, err := s.store.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nodes for healthy filter: %w", err)
	}

	filtered := make([]contractsnode.NodeRecord, 0)
	for _, node := range nodes {
		if node.HealthState == "healthy" {
			filtered = append(filtered, node)
		}
	}
	return filtered, nil
}

func (s *StoreBackedService) FindByCompany(ctx context.Context, companyID string) ([]contractsnode.NodeRecord, error) {
	nodes, err := s.store.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nodes for company %s: %w", companyID, err)
	}

	filtered := make([]contractsnode.NodeRecord, 0)
	for _, node := range nodes {
		if node.CompanyID == companyID {
			filtered = append(filtered, node)
		}
	}
	return filtered, nil
}

func (s *StoreBackedService) FindAgentCandidates(ctx context.Context, companyID string, departmentID string) ([]AgentCandidate, error) {
	nodes, err := s.store.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nodes for agent discovery: %w", err)
	}

	var candidates []AgentCandidate
	for _, n := range nodes {
		if n.CompanyID != companyID {
			continue
		}
		if n.LifecycleState != "active" || n.HealthState != "healthy" {
			continue
		}
		if !containsDepartment(n.DepartmentScope, departmentID) {
			continue
		}

		_, agents, err := s.store.GetNodeAgentCatalog(ctx, n.NodeID)
		if err != nil {
			continue
		}

		for _, a := range agents {
			if !a.Targetable {
				continue
			}
			if !containsDepartment(a.DepartmentScope, departmentID) {
				continue
			}
			candidates = append(candidates, AgentCandidate{
				NodeID:          n.NodeID,
				AgentID:         a.AgentID,
				DepartmentScope: a.DepartmentScope,
				Targetable:      a.Targetable,
			})
		}
	}
	return candidates, nil
}

func containsDepartment(scopes []string, target string) bool {
	if len(scopes) == 0 {
		return true
	}
	if target == "" {
		return true
	}
	for _, s := range scopes {
		if s == target {
			return true
		}
	}
	return false
}
