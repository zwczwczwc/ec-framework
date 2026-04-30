package tasks

import (
	"context"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type Orchestrator interface {
	CreateTask(ctx context.Context, task contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error)
	SaveTask(ctx context.Context, task contractsruntime.RuntimeTask) error
	AdvanceState(ctx context.Context, taskID string, nextState string) error
	AppendEvent(ctx context.Context, event contractsruntime.TaskEvent) error
	ApplySupplementalInput(ctx context.Context, taskID string, payload map[string]any) error
	RecordAdapterEvent(ctx context.Context, taskID string, eventType string, payload map[string]any, actor string) error
	RecordTaskResult(ctx context.Context, taskID string, result contractsruntime.TaskResult, actor string) error
	CancelTask(ctx context.Context, taskID string) error
	GetTask(ctx context.Context, taskID string) (contractsruntime.RuntimeTask, error)
}
