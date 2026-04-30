package governance

import (
	"context"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type Hooks interface {
	PreAction(ctx context.Context, event contractsruntime.GovernanceEvent) error
	PostAction(ctx context.Context, event contractsruntime.GovernanceEvent) error
}
