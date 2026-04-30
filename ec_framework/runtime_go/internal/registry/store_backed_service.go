package registry

import (
	"context"
	"fmt"
	"time"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type StoreBackedService struct {
	store internalstore.StateStore
}

func NewStoreBackedService(store internalstore.StateStore) *StoreBackedService {
	return &StoreBackedService{store: store}
}

func (s *StoreBackedService) Register(ctx context.Context, node contractsnode.NodeRecord) error {
	return s.store.SaveNode(ctx, node)
}

func (s *StoreBackedService) Renew(ctx context.Context, nodeID string) error {
	return s.RenewWithCatalogVersion(ctx, nodeID, "")
}

func (s *StoreBackedService) RenewWithCatalogVersion(ctx context.Context, nodeID string, catalogVersion string) error {
	node, err := s.store.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("get node %s for renewal: %w", nodeID, err)
	}

	now := time.Now().UTC()
	node.LastHeartbeatAt = &now
	node.LastSeenAt = &now
	if catalogVersion != "" {
		node.AgentCatalogVersion = catalogVersion
		node.AdvertisedAt = &now
	}
	return s.store.SaveNode(ctx, node)
}

func (s *StoreBackedService) Deregister(ctx context.Context, nodeID string) error {
	return s.store.DeleteNode(ctx, nodeID)
}

func (s *StoreBackedService) Get(ctx context.Context, nodeID string) (contractsnode.NodeRecord, error) {
	return s.store.GetNode(ctx, nodeID)
}

func (s *StoreBackedService) List(ctx context.Context) ([]contractsnode.NodeRecord, error) {
	return s.store.ListNodes(ctx)
}
