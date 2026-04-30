package health

import (
	"context"
	"testing"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type compileTimeManager struct{}

func (compileTimeManager) UpdateHealth(context.Context, string, contractsnode.NodeHealthState) error {
	return nil
}
func (compileTimeManager) GetHealth(context.Context, string) (contractsnode.NodeHealthState, error) {
	return contractsnode.NodeHealthHealthy, nil
}
func (compileTimeManager) RecordProbe(context.Context, string, contractsnode.NodeHealthState) error {
	return nil
}

func TestManagerUsesHealthContracts(t *testing.T) {
	var manager Manager = compileTimeManager{}
	_, _ = manager.GetHealth(context.Background(), "node-1")
}
