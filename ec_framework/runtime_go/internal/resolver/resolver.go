package resolver

import (
	"context"
	"errors"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

var ErrTargetAgentNotFound = errors.New("target agent not found")

type ResolveInput struct {
	CompanyID     string
	DepartmentID  string
	TargetNodeID  string
	TargetAgentID string
}

type ResolutionResult struct {
	NodeID  string
	AgentID string
}

type Service interface {
	Resolve(ctx context.Context, taskContext contractsruntime.TaskContext) (string, error)
	ResolveTarget(ctx context.Context, input ResolveInput) (ResolutionResult, error)
}
