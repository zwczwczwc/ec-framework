package dispatch

import (
	"fmt"

	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
)

type MapAdapterRegistry struct {
	adapters map[string]internaladapters.Adapter
}

func NewMapAdapterRegistry(adapters map[string]internaladapters.Adapter) *MapAdapterRegistry {
	return &MapAdapterRegistry{adapters: adapters}
}

func (r *MapAdapterRegistry) AdapterForNode(nodeID string) (internaladapters.Adapter, error) {
	adapter, ok := r.adapters[nodeID]
	if !ok || adapter == nil {
		return nil, fmt.Errorf("adapter for node %s not found", nodeID)
	}
	return adapter, nil
}
