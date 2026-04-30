package api

import (
	"context"
	"database/sql"
	"testing"

	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type fakeExecDB struct{}
type fakeQueryDB struct{}
type fakeRow struct{}

func (fakeExecDB) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, nil
}

func (fakeQueryDB) QueryRowContext(context.Context, string, ...any) internalstore.RowScanner {
	return fakeRow{}
}

func (fakeQueryDB) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, nil
}

func (fakeRow) Scan(...any) error {
	return nil
}

func TestNewStateStoreDefaultsToMemoryStore(t *testing.T) {
	stateStore := NewStateStore("")

	if _, ok := stateStore.(*internalstore.MemoryStateStore); !ok {
		t.Fatalf("expected memory state store by default, got %T", stateStore)
	}
}

func TestNewStateStoreFallsBackToMemoryForUnknownBackend(t *testing.T) {
	stateStore := NewStateStore("unknown-backend")

	if _, ok := stateStore.(*internalstore.MemoryStateStore); !ok {
		t.Fatalf("expected memory state store for unknown backend, got %T", stateStore)
	}
}

func TestNewStateStoreConnectsToPostgresWhenAvailable(t *testing.T) {
	stateStore := NewStateStore("postgres")

	if _, ok := stateStore.(*internalstore.PostgresStateStore); !ok {
		t.Fatalf("expected postgres state store when postgres is available, got %T", stateStore)
	}
}

func TestNewPostgresBackedStateStoreUsesPostgresStore(t *testing.T) {
	stateStore := NewPostgresBackedStateStore(fakeExecDB{}, fakeQueryDB{})

	if _, ok := stateStore.(*internalstore.PostgresStateStore); !ok {
		t.Fatalf("expected postgres state store, got %T", stateStore)
	}
}
