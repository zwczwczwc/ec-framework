package health

import (
	"context"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type Manager interface {
	UpdateHealth(ctx context.Context, nodeID string, state contractsnode.NodeHealthState) error
	GetHealth(ctx context.Context, nodeID string) (contractsnode.NodeHealthState, error)
	RecordProbe(ctx context.Context, nodeID string, state contractsnode.NodeHealthState) error
}
