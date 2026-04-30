package logging

import (
	"context"
	"log/slog"
	"testing"
)

func TestWithTraceIDAndTraceID(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-123")
	if got := TraceID(ctx); got != "trace-123" {
		t.Fatalf("expected trace_id %q, got %q", "trace-123", got)
	}
}

func TestTraceIDReturnsEmptyWhenMissing(t *testing.T) {
	if got := TraceID(context.Background()); got != "" {
		t.Fatalf("expected empty trace_id, got %q", got)
	}
}

func TestWithTaskIDAndTaskID(t *testing.T) {
	ctx := WithTaskID(context.Background(), "task-456")
	if got := TaskID(ctx); got != "task-456" {
		t.Fatalf("expected task_id %q, got %q", "task-456", got)
	}
}

func TestTaskIDReturnsEmptyWhenMissing(t *testing.T) {
	if got := TaskID(context.Background()); got != "" {
		t.Fatalf("expected empty task_id, got %q", got)
	}
}

func TestWithNodeIDAndNodeID(t *testing.T) {
	ctx := WithNodeID(context.Background(), "node-789")
	if got := NodeID(ctx); got != "node-789" {
		t.Fatalf("expected node_id %q, got %q", "node-789", got)
	}
}

func TestNodeIDReturnsEmptyWhenMissing(t *testing.T) {
	if got := NodeID(context.Background()); got != "" {
		t.Fatalf("expected empty node_id, got %q", got)
	}
}

func TestContextAttrsReturnsAllPresent(t *testing.T) {
	ctx := WithTraceID(context.Background(), "t1")
	ctx = WithTaskID(ctx, "tk1")
	ctx = WithNodeID(ctx, "n1")
	attrs := ContextAttrs(ctx)
	if len(attrs) != 3 {
		t.Fatalf("expected 3 attrs, got %d", len(attrs))
	}
	found := map[string]string{}
	for _, attr := range attrs {
		found[attr.Key] = attr.Value.String()
	}
	if found["trace_id"] != "t1" {
		t.Fatalf("expected trace_id t1, got %q", found["trace_id"])
	}
	if found["task_id"] != "tk1" {
		t.Fatalf("expected task_id tk1, got %q", found["task_id"])
	}
	if found["node_id"] != "n1" {
		t.Fatalf("expected node_id n1, got %q", found["node_id"])
	}
}

func TestContextAttrsReturnsOnlyPresent(t *testing.T) {
	ctx := WithTraceID(context.Background(), "t1")
	attrs := ContextAttrs(ctx)
	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}
	if attrs[0].Key != "trace_id" {
		t.Fatalf("expected key trace_id, got %q", attrs[0].Key)
	}
}

func TestContextAttrsReturnsEmptyWhenNoneSet(t *testing.T) {
	attrs := ContextAttrs(context.Background())
	if len(attrs) != 0 {
		t.Fatalf("expected 0 attrs, got %d", len(attrs))
	}
}

func TestContextAttrsReturnsSlogStringAttrs(t *testing.T) {
	ctx := WithTraceID(context.Background(), "abc")
	attrs := ContextAttrs(ctx)
	if attrs[0].Value.Kind() != slog.KindString {
		t.Fatalf("expected KindString, got %v", attrs[0].Value.Kind())
	}
}

func TestContextKeysDoNotCollide(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-val")
	ctx = WithTaskID(ctx, "task-val")
	ctx = WithNodeID(ctx, "node-val")
	if TraceID(ctx) != "trace-val" {
		t.Fatalf("trace_id overwritten, got %q", TraceID(ctx))
	}
	if TaskID(ctx) != "task-val" {
		t.Fatalf("task_id overwritten, got %q", TaskID(ctx))
	}
	if NodeID(ctx) != "node-val" {
		t.Fatalf("node_id overwritten, got %q", NodeID(ctx))
	}
}
