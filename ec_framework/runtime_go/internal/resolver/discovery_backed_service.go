package resolver

import (
	"context"
	"fmt"

	discovery "ec-framework/ec_framework/runtime_go/internal/discovery"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type DiscoveryBackedService struct {
	discovery discovery.Service
}

func NewDiscoveryBackedService(discovery discovery.Service) *DiscoveryBackedService {
	return &DiscoveryBackedService{discovery: discovery}
}

func (s *DiscoveryBackedService) Resolve(ctx context.Context, taskContext contractsruntime.TaskContext) (string, error) {
	rules := DefaultRoutingRules()
	capabilityKind := rules.Resolve(RouteInputFromTaskContext(taskContext, "task"))

	nodes, err := s.discovery.FindHealthy(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to find healthy nodes: %w", err)
	}

	for _, node := range nodes {
		if node.CapabilityProfile.CapabilityKind == capabilityKind {
			return node.NodeID, nil
		}
	}

	capabilityID := taskContext.Constraints["capability_id"]
	if capabilityID != "" {
		capNodes, capErr := s.discovery.FindByCapability(ctx, capabilityID)
		if capErr != nil {
			return "", fmt.Errorf("failed to find nodes by capability %q: %w", capabilityID, capErr)
		}
		if len(capNodes) > 0 {
			return capNodes[0].NodeID, nil
		}
	}

	return "", fmt.Errorf("no node found for capability kind %q", capabilityKind)
}

func (s *DiscoveryBackedService) ResolveTarget(ctx context.Context, input ResolveInput) (ResolutionResult, error) {
	if input.TargetAgentID != "" {
		candidates, err := s.discovery.FindAgentCandidates(ctx, input.CompanyID, input.DepartmentID)
		if err != nil {
			return ResolutionResult{}, fmt.Errorf("find agent candidates: %w", err)
		}

		for _, c := range candidates {
			if input.TargetNodeID != "" && c.NodeID != input.TargetNodeID {
				continue
			}
			if c.AgentID == input.TargetAgentID {
				return ResolutionResult{NodeID: c.NodeID, AgentID: c.AgentID}, nil
			}
		}

		return ResolutionResult{}, ErrTargetAgentNotFound
	}

	nodes, err := s.discovery.FindByCompany(ctx, input.CompanyID)
	if err != nil {
		return ResolutionResult{}, fmt.Errorf("find nodes by company: %w", err)
	}

	for _, n := range nodes {
		if n.LifecycleState == "active" && n.HealthState == "healthy" {
			return ResolutionResult{NodeID: n.NodeID}, nil
		}
	}

	return ResolutionResult{}, fmt.Errorf("no healthy node found for company %q", input.CompanyID)
}
