package api

import (
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"

	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

// pgSQLAdapter wraps *sql.DB to satisfy PostgresQueryDB by adapting
// QueryRowContext's *sql.Row return into a RowScanner.
type pgSQLAdapter struct {
	*sql.DB
}

func (a *pgSQLAdapter) QueryRowContext(ctx context.Context, query string, args ...any) internalstore.RowScanner {
	return a.DB.QueryRowContext(ctx, query, args...)
}

func NewStateStore(backend string) internalstore.StateStore {
	if backend == "postgres" {
		dsn := os.Getenv("POSTGRES_DSN")
		if dsn == "" {
			dsn = "postgres://postgres@localhost:5432/ec_framework?sslmode=disable"
		}
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			log.Printf("failed to open postgres connection: %v, falling back to memory store", err)
			return internalstore.NewMemoryStateStore()
		}
		if err := db.Ping(); err != nil {
			log.Printf("failed to ping postgres: %v, falling back to memory store", err)
			return internalstore.NewMemoryStateStore()
		}
		log.Println("using PostgresStateStore with real database connection")
		return internalstore.NewPostgresStateStore(&pgSQLAdapter{DB: db})
	}
	return internalstore.NewMemoryStateStore()
}

func NewPostgresBackedStateStore(
	execDB internalstore.PostgresExecDB,
	queryDB internalstore.PostgresQueryDB,
) internalstore.StateStore {
	return internalstore.NewPostgresStateStore(struct {
		internalstore.PostgresExecDB
		internalstore.PostgresQueryDB
	}{
		PostgresExecDB:  execDB,
		PostgresQueryDB: queryDB,
	})
}
