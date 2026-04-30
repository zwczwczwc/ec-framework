package handoff

import (
	"context"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

// EventAppender abstracts event persistence so the handoff router can emit
// events without depending on a concrete orchestrator or store.
type EventAppender interface {
	AppendEvent(ctx context.Context, event contractsruntime.TaskEvent) error
}
