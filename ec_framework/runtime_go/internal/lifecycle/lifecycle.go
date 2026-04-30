package lifecycle

import (
	"context"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type Manager interface {
	Join(ctx context.Context, node contractsnode.NodeRecord) error
	Leave(ctx context.Context, nodeID string) error
	Drain(ctx context.Context, nodeID string) error
	Replace(ctx context.Context, nodeID string, replacementNodeID string) error
	Retire(ctx context.Context, nodeID string) error
	UpdateState(ctx context.Context, nodeID string, state contractsnode.NodeLifecycleState) error
}
