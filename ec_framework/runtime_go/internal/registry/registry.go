package registry

import (
	"context"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type Service interface {
	Register(ctx context.Context, node contractsnode.NodeRecord) error
	Renew(ctx context.Context, nodeID string) error
	RenewWithCatalogVersion(ctx context.Context, nodeID string, catalogVersion string) error
	Deregister(ctx context.Context, nodeID string) error
	Get(ctx context.Context, nodeID string) (contractsnode.NodeRecord, error)
	List(ctx context.Context) ([]contractsnode.NodeRecord, error)
}
