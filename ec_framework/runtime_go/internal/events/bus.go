package events

import (
	"context"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type Bus interface {
	Publish(ctx context.Context, topic string, event contractsruntime.TaskEvent) error
	Subscribe(ctx context.Context, topic string) (<-chan contractsruntime.TaskEvent, error)
}
