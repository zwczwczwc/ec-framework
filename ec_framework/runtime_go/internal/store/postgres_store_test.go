package store

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type execRecorder struct {
	query string
	args  []any
}

func (r *execRecorder) ExecContext(_ context.Context, query string, args ...any) (sql.Result, error) {
	r.query = query
	r.args = args
	return nil, nil
}

func TestPostgresStateStoreSaveTaskUsesTasksInsert(t *testing.T) {
	recorder := &execRecorder{}
	stateStore := NewPostgresExecStore(recorder)
	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		CompanyID:       "company-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			InputPayload: map[string]any{"text": "hello"},
		},
		CurrentState: "created",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	if recorder.query == "" {
		t.Fatal("expected SaveTask to execute a query")
	}
	if len(recorder.args) != 12 {
		t.Fatalf("expected 12 args, got %d", len(recorder.args))
	}
}

type queryTaskStub struct {
	taskJSON []byte
}

func (s *queryTaskStub) QueryRowContext(_ context.Context, _ string, _ ...any) RowScanner {
	return rowStub{values: []any{
		"task-1",
		"trace-1",
		"company-1",
		"req-1",
		"task",
		s.taskJSON,
		[]byte(`{"priority":"high"}`),
		"created",
		"",
		"",
		time.Date(2026, 4, 24, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 24, 0, 0, 0, 0, time.UTC),
		}}
}

func (s *queryTaskStub) QueryContext(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
	return nil, nil
}

func TestPostgresStateStoreGetTaskDecodesStoredTask(t *testing.T) {
	stateStore := NewPostgresQueryStore(&queryTaskStub{taskJSON: []byte(`{"input_payload":{"text":"hello"},"source_summary":"user-1"}`)})

	task, err := stateStore.GetTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}

	if task.TaskID != "task-1" {
		t.Fatalf("expected task id task-1, got %q", task.TaskID)
	}
	if task.TaskContext.InputPayload["text"] != "hello" {
		t.Fatalf("expected task payload to be decoded")
	}
}

type rowStub struct {
	values []any
	err    error
}

func (r rowStub) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	for index := range dest {
		switch value := dest[index].(type) {
		case *string:
			*value = r.values[index].(string)
		case *[]byte:
			*value = r.values[index].([]byte)
		case *time.Time:
			*value = r.values[index].(time.Time)
		default:
			return errors.New("unexpected scan type")
		}
	}
	return nil
}
