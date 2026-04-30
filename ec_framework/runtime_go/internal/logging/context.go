package logging

import (
	"context"
	"log/slog"
)

type contextKey string

const (
	traceIDKey contextKey = "trace_id"
	taskIDKey  contextKey = "task_id"
	nodeIDKey  contextKey = "node_id"
)

// WithTraceID returns a new context with the given trace_id value.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// WithTaskID returns a new context with the given task_id value.
func WithTaskID(ctx context.Context, taskID string) context.Context {
	return context.WithValue(ctx, taskIDKey, taskID)
}

// WithNodeID returns a new context with the given node_id value.
func WithNodeID(ctx context.Context, nodeID string) context.Context {
	return context.WithValue(ctx, nodeIDKey, nodeID)
}

// TraceID extracts the trace_id from the context, or returns an empty string.
func TraceID(ctx context.Context) string {
	v, _ := ctx.Value(traceIDKey).(string)
	return v
}

// TaskID extracts the task_id from the context, or returns an empty string.
func TaskID(ctx context.Context) string {
	v, _ := ctx.Value(taskIDKey).(string)
	return v
}

// NodeID extracts the node_id from the context, or returns an empty string.
func NodeID(ctx context.Context) string {
	v, _ := ctx.Value(nodeIDKey).(string)
	return v
}

// ContextAttrs returns slog.Attr values for all non-empty context identifiers.
// Use this with slog.LogAttrs to include context identifiers in structured log entries.
func ContextAttrs(ctx context.Context) []slog.Attr {
	var attrs []slog.Attr
	if id := TraceID(ctx); id != "" {
		attrs = append(attrs, slog.String("trace_id", id))
	}
	if id := TaskID(ctx); id != "" {
		attrs = append(attrs, slog.String("task_id", id))
	}
	if id := NodeID(ctx); id != "" {
		attrs = append(attrs, slog.String("node_id", id))
	}
	return attrs
}

// LogAttrs is a convenience function that calls slog.LogAttrs with context
// identifiers prepended to the provided attributes.
func LogAttrs(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	allAttrs := ContextAttrs(ctx)
	allAttrs = append(allAttrs, attrs...)
	slog.LogAttrs(ctx, level, msg, allAttrs...)
}
