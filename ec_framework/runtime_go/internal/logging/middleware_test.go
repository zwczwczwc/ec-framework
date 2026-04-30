package logging

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTraceMiddlewareExtractsHeader(t *testing.T) {
	var receivedTraceID string
	handler := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedTraceID = TraceID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("X-Trace-ID", "incoming-trace-123")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if receivedTraceID != "incoming-trace-123" {
		t.Fatalf("expected trace_id %q, got %q", "incoming-trace-123", receivedTraceID)
	}
}

func TestTraceMiddlewareGeneratesWhenMissing(t *testing.T) {
	var receivedTraceID string
	handler := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedTraceID = TraceID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if receivedTraceID == "" {
		t.Fatal("expected generated trace_id, got empty string")
	}
	// 16 bytes hex-encoded = 32 characters
	if len(receivedTraceID) != 32 {
		t.Fatalf("expected 32-char trace_id, got %d chars: %q", len(receivedTraceID), receivedTraceID)
	}
}

func TestTraceMiddlewareGeneratesUniqueIDs(t *testing.T) {
	var ids []string
	handler := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ids = append(ids, TraceID(r.Context()))
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}

	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("duplicate trace_id generated: %q", id)
		}
		seen[id] = true
	}
}

func TestTraceMiddlewarePreservesOtherContext(t *testing.T) {
	ctx := WithTaskID(context.Background(), "task-abc")
	var receivedTaskID string
	handler := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedTaskID = TaskID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/test", nil).WithContext(ctx)
	req.Header.Set("X-Trace-ID", "trace-xyz")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if receivedTaskID != "task-abc" {
		t.Fatalf("expected task_id %q to be preserved, got %q", "task-abc", receivedTaskID)
	}
}
