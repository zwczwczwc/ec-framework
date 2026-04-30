package discovery

import (
	"context"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type AgentCandidate struct {
	NodeID          string   `json:"node_id"`
	AgentID         string   `json:"agent_id"`
	DepartmentScope []string `json:"department_scope,omitempty"`
	Targetable      bool     `json:"targetable"`
	CatalogStale    bool     `json:"catalog_stale"`
}

type Service interface {
	FindByCapability(ctx context.Context, capabilityID string) ([]contractsnode.NodeRecord, error)
	FindHealthy(ctx context.Context) ([]contractsnode.NodeRecord, error)
	FindByCompany(ctx context.Context, companyID string) ([]contractsnode.NodeRecord, error)
	FindAgentCandidates(ctx context.Context, companyID string, departmentID string) ([]AgentCandidate, error)
}
