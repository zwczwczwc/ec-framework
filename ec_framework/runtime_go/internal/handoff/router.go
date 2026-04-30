package handoff

import (
	"context"

	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type Router interface {
	InitiateHandoff(ctx context.Context, handoff contractshandoff.HandoffRecord) (contractshandoff.HandoffRecord, error)
	AcceptHandoff(ctx context.Context, handoffID string) error
	RejectHandoff(ctx context.Context, handoffID string, reason string) error
	CompleteHandoff(ctx context.Context, handoffID string, result contractsruntime.TaskResult) error
}
