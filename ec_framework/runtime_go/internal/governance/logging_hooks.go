package governance

import (
	"context"
	"log/slog"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

// LoggingHooks implements Hooks by emitting structured log entries for
// every governance pre-action and post-action event.
type LoggingHooks struct{}

// NewLoggingHooks returns a LoggingHooks ready for use as a governance.Hooks.
func NewLoggingHooks() *LoggingHooks {
	return &LoggingHooks{}
}

func (h *LoggingHooks) PreAction(ctx context.Context, event contractsruntime.GovernanceEvent) error {
	slog.Info("governance pre-action",
		"event_type", event.EventType,
		"trace_id", event.TraceID,
		"task_id", event.TaskID,
		"node_id", event.NodeID,
		"install_id", event.InstallID,
		"actor", event.Actor,
	)
	return nil
}

func (h *LoggingHooks) PostAction(ctx context.Context, event contractsruntime.GovernanceEvent) error {
	slog.Info("governance post-action",
		"event_type", event.EventType,
		"trace_id", event.TraceID,
		"task_id", event.TaskID,
		"node_id", event.NodeID,
		"install_id", event.InstallID,
		"actor", event.Actor,
	)
	return nil
}
