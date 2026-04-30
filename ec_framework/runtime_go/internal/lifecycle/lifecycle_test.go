package lifecycle

import (
	"context"
	"testing"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type compileTimeManager struct{}

func (compileTimeManager) Join(context.Context, contractsnode.NodeRecord) error { return nil }
func (compileTimeManager) Leave(context.Context, string) error { return nil }
func (compileTimeManager) Drain(context.Context, string) error { return nil }
func (compileTimeManager) Replace(context.Context, string, string) error { return nil }
func (compileTimeManager) Retire(context.Context, string) error { return nil }
func (compileTimeManager) UpdateState(context.Context, string, contractsnode.NodeLifecycleState) error {
	return nil
}

func TestManagerUsesNodeContracts(t *testing.T) {
	var manager Manager = compileTimeManager{}
	_ = manager.Join(context.Background(), contractsnode.NodeRecord{})
}
