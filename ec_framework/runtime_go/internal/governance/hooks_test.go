package governance

import (
	"context"
	"testing"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type compileTimeHooks struct{}

func (compileTimeHooks) PreAction(context.Context, contractsruntime.GovernanceEvent) error { return nil }
func (compileTimeHooks) PostAction(context.Context, contractsruntime.GovernanceEvent) error { return nil }

func TestHooksUseGovernanceEventContract(t *testing.T) {
	var hooks Hooks = compileTimeHooks{}
	_ = hooks.PreAction(context.Background(), contractsruntime.GovernanceEvent{})
}
