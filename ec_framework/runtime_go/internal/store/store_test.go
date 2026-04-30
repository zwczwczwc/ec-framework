package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractspkg "ec-framework/ec_framework/runtime_go/contracts/pkg"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
)

// ---------------------------------------------------------------------------
// Compile-time interface check (preserved from original)
// ---------------------------------------------------------------------------

type compileTimeStateStore struct{}

func (compileTimeStateStore) SaveNode(context.Context, contractsnode.NodeRecord) error { return nil }
func (compileTimeStateStore) GetNode(context.Context, string) (contractsnode.NodeRecord, error) {
	return contractsnode.NodeRecord{}, nil
}
func (compileTimeStateStore) ListNodes(context.Context) ([]contractsnode.NodeRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) DeleteNode(context.Context, string) error { return nil }
func (compileTimeStateStore) SaveTask(context.Context, contractsruntime.RuntimeTask) error { return nil }
func (compileTimeStateStore) GetTask(context.Context, string) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, nil
}
func (compileTimeStateStore) ListTasks(context.Context) ([]contractsruntime.RuntimeTask, error) {
	return nil, nil
}
func (compileTimeStateStore) SaveHandoff(context.Context, contractshandoff.HandoffRecord) error { return nil }
func (compileTimeStateStore) GetHandoff(context.Context, string) (contractshandoff.HandoffRecord, error) {
	return contractshandoff.HandoffRecord{}, nil
}
func (compileTimeStateStore) ListHandoffsForTask(context.Context, string) ([]contractshandoff.HandoffRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) ListAllHandoffs(context.Context) ([]contractshandoff.HandoffRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) AppendEvent(context.Context, contractsruntime.TaskEvent) error { return nil }
func (compileTimeStateStore) QueryEvents(context.Context, string) ([]contractsruntime.TaskEvent, error) {
	return nil, nil
}
func (compileTimeStateStore) SaveInstallRecord(context.Context, contractsinstall.InstallRecord) error {
	return nil
}
func (compileTimeStateStore) GetInstallRecord(context.Context, string) (contractsinstall.InstallRecord, error) {
	return contractsinstall.InstallRecord{}, nil
}
func (compileTimeStateStore) ListInstallRecords(context.Context) ([]contractsinstall.InstallRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) ListNodesFiltered(context.Context, string, string) ([]contractsnode.NodeRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) ListTasksFiltered(context.Context, string, int, int) ([]contractsruntime.RuntimeTask, error) {
	return nil, nil
}
func (compileTimeStateStore) ListInstallRecordsFiltered(context.Context, string, string, int, int) ([]contractsinstall.InstallRecord, error) {
	return nil, nil
}

func (compileTimeStateStore) SaveGovernanceRecord(context.Context, contractsgovernance.GovernanceRecord) error {
	return nil
}
func (compileTimeStateStore) GetGovernanceRecord(context.Context, string) (contractsgovernance.GovernanceRecord, error) {
	return contractsgovernance.GovernanceRecord{}, nil
}
func (compileTimeStateStore) ListGovernanceRecords(context.Context) ([]contractsgovernance.GovernanceRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) ListGovernanceRecordsFiltered(context.Context, string, string) ([]contractsgovernance.GovernanceRecord, error) {
	return nil, nil
}

func (compileTimeStateStore) SaveAuditEvent(context.Context, contractsaudit.AuditEvent) error {
	return nil
}
func (compileTimeStateStore) GetAuditEvent(context.Context, string) (contractsaudit.AuditEvent, error) {
	return contractsaudit.AuditEvent{}, nil
}
func (compileTimeStateStore) ListAuditEvents(context.Context) ([]contractsaudit.AuditEvent, error) {
	return nil, nil
}

func (compileTimeStateStore) SavePackage(context.Context, contractspkg.PackageRecord) error {
	return nil
}
func (compileTimeStateStore) GetPackage(context.Context, string) (contractspkg.PackageRecord, error) {
	return contractspkg.PackageRecord{}, nil
}
func (compileTimeStateStore) ListPackages(context.Context) ([]contractspkg.PackageRecord, error) {
	return nil, nil
}
func (compileTimeStateStore) SavePackageVersion(context.Context, contractspkg.PackageVersion) error {
	return nil
}
func (compileTimeStateStore) GetPackageVersion(context.Context, string, string) (contractspkg.PackageVersion, error) {
	return contractspkg.PackageVersion{}, nil
}
func (compileTimeStateStore) ListPackageVersions(context.Context, string) ([]contractspkg.PackageVersion, error) {
	return nil, nil
}

func (compileTimeStateStore) SaveMetaMemberConfig(context.Context, string, map[string]any) error {
	return nil
}
func (compileTimeStateStore) GetMetaMemberConfig(context.Context, string) (map[string]any, error) {
	return nil, nil
}

func (compileTimeStateStore) SaveWorkflowTemplate(context.Context, contractswf.WorkflowTemplate) error {
	return nil
}
func (compileTimeStateStore) GetWorkflowTemplate(context.Context, string) (contractswf.WorkflowTemplate, error) {
	return contractswf.WorkflowTemplate{}, nil
}
func (compileTimeStateStore) ListWorkflowTemplates(context.Context) ([]contractswf.WorkflowTemplate, error) {
	return nil, nil
}
func (compileTimeStateStore) ListWorkflowTemplatesFiltered(context.Context, string) ([]contractswf.WorkflowTemplate, error) {
	return nil, nil
}
func (compileTimeStateStore) SaveWorkflowInstance(context.Context, contractswf.WorkflowInstance) error {
	return nil
}
func (compileTimeStateStore) GetWorkflowInstance(context.Context, string) (contractswf.WorkflowInstance, error) {
	return contractswf.WorkflowInstance{}, nil
}
func (compileTimeStateStore) ListWorkflowInstances(context.Context) ([]contractswf.WorkflowInstance, error) {
	return nil, nil
}

func (compileTimeStateStore) SaveAdmissionReport(context.Context, contractsadmission.AdmissionReport) error {
	return nil
}
func (compileTimeStateStore) GetAdmissionReport(context.Context, string) (contractsadmission.AdmissionReport, error) {
	return contractsadmission.AdmissionReport{}, nil
}
func (compileTimeStateStore) ListAdmissionReports(context.Context) ([]contractsadmission.AdmissionReport, error) {
	return nil, nil
}

func (compileTimeStateStore) SaveNodeAgentCatalog(context.Context, string, string, []contractsnode.AgentAdvertisement) error {
	return nil
}
func (compileTimeStateStore) GetNodeAgentCatalog(context.Context, string) (string, []contractsnode.AgentAdvertisement, error) {
	return "", nil, nil
}

func TestStateStoreUsesContractTypes(t *testing.T) {
	var stateStore StateStore = compileTimeStateStore{}
	_, _ = stateStore.GetTask(context.Background(), "task-1")
}

// ---------------------------------------------------------------------------
// Mock types for PostgresStateStore tests
// ---------------------------------------------------------------------------

// mockRowScanner implements RowScanner for QueryRowContext results.
type mockRowScanner struct {
	scanErr error
	values  []any // values to write into Scan destinations
}

func (m *mockRowScanner) Scan(dest ...any) error {
	if m.scanErr != nil {
		return m.scanErr
	}
	if len(dest) != len(m.values) {
		return fmt.Errorf("mockRowScanner: expected %d dest values, got %d", len(m.values), len(dest))
	}
	for i, v := range m.values {
		if err := scanValue(dest[i], v); err != nil {
			return fmt.Errorf("mockRowScanner index %d: %w", i, err)
		}
	}
	return nil
}

// scanValue writes a mock value into a Scan destination pointer.
func scanValue(dest, v any) error {
	switch d := dest.(type) {
	case *string:
		if v == nil {
			*d = ""
		} else {
			*d = v.(string)
		}
	case *[]byte:
		if v == nil {
			*d = nil
		} else {
			*d = v.([]byte)
		}
	case *time.Time:
		if v == nil {
			*d = time.Time{}
		} else {
			*d = v.(time.Time)
		}
	case **time.Time:
		if v == nil {
			*d = nil
		} else {
			// v may be *time.Time or time.Time
			switch tv := v.(type) {
			case *time.Time:
				*d = tv
			case time.Time:
				cp := tv
				*d = &cp
			default:
				return fmt.Errorf("unsupported value type %T for **time.Time dest", v)
			}
		}
	default:
		return fmt.Errorf("unsupported dest type %T", dest)
	}
	return nil
}

// mockRows implements *sql.Rows for QueryContext results.
type mockRows struct {
	rows    [][]any    // each row is a slice of values
	index   int        // current row index
	scanErr error      // error to return from Scan
	close  func()      // optional close callback
}

func (m *mockRows) Close() error {
	if m.close != nil {
		m.close()
	}
	return nil
}

func (m *mockRows) Next() bool {
	if m.index < len(m.rows) {
		return true
	}
	return false
}

func (m *mockRows) Scan(dest ...any) error {
	if m.scanErr != nil {
		return m.scanErr
	}
	row := m.rows[m.index]
	m.index++
	if len(dest) != len(row) {
		return fmt.Errorf("mockRows.Scan: expected %d dest values, got %d", len(row), len(dest))
	}
	for i, v := range row {
		if err := scanValue(dest[i], v); err != nil {
			return fmt.Errorf("mockRows.Scan index %d: %w", i, err)
		}
	}
	return nil
}

func (m *mockRows) Err() error { return nil }

// mockQueryDB implements PostgresQueryDB.
type mockQueryDB struct {
	queryRowFn func(ctx context.Context, query string, args ...any) RowScanner
	queryFn    func(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (m *mockQueryDB) QueryRowContext(ctx context.Context, query string, args ...any) RowScanner {
	if m.queryRowFn != nil {
		return m.queryRowFn(ctx, query, args...)
	}
	return &mockRowScanner{scanErr: errors.New("queryRowFn not configured")}
}

func (m *mockQueryDB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if m.queryFn != nil {
		return m.queryFn(ctx, query, args...)
	}
	return nil, errors.New("queryFn not configured")
}

// mockExecDB implements PostgresExecDB.
type mockExecDB struct {
	execFn func(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (m *mockExecDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if m.execFn != nil {
		return m.execFn(ctx, query, args...)
	}
	return nil, nil
}

// mockFullDB implements both PostgresExecDB and PostgresQueryDB.
type mockFullDB struct {
	mockExecDB
	mockQueryDB
}

// ---------------------------------------------------------------------------
// PostgresStateStore constructor tests
// ---------------------------------------------------------------------------

func TestNewPostgresExecStore(t *testing.T) {
	db := &mockExecDB{}
	store := NewPostgresExecStore(db)
	if store == nil {
		t.Fatal("expected non-nil store")
	}
	if store.execDB != db {
		t.Fatal("execDB not set correctly")
	}
}

func TestNewPostgresQueryStore(t *testing.T) {
	db := &mockQueryDB{}
	store := NewPostgresQueryStore(db)
	if store == nil {
		t.Fatal("expected non-nil store")
	}
	if store.queryDB != db {
		t.Fatal("queryDB not set correctly")
	}
}

func TestNewPostgresStateStore(t *testing.T) {
	db := &mockFullDB{}
	store := NewPostgresStateStore(db)
	if store == nil {
		t.Fatal("expected non-nil store")
	}
	if store.execDB != db || store.queryDB != db {
		t.Fatal("execDB or queryDB not set correctly")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore SaveNode / GetNode tests
// ---------------------------------------------------------------------------

func TestPostgresSaveNode(t *testing.T) {
	var capturedArgs []any
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, args ...any) (sql.Result, error) {
			capturedArgs = args
			return nil, nil
		},
	}
	store := NewPostgresExecStore(execDB)

	now := time.Now().UTC()
	node := contractsnode.NodeRecord{
		NodeID:          "node-1",
		CompanyID:       "company-1",
		NodeKind:        "agent",
		AdapterType:     "hermes",
		DisplayName:     "Hermes Node",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-1",
			CapabilityKind: "llm",
		},
		LifecycleState:  "active",
		HealthState:     "healthy",
		LastHeartbeatAt: &now,
		LastSeenAt:      &now,
	}

	if err := store.SaveNode(context.Background(), node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	// Verify positional args: node_id, company_id, node_kind, adapter_type,
	// display_name, capability_profile_json, lifecycle_state, health_state,
	// last_heartbeat_at, last_seen_at
	if len(capturedArgs) != 10 {
		t.Fatalf("expected 10 args, got %d", len(capturedArgs))
	}
	if capturedArgs[0] != "node-1" {
		t.Fatalf("expected arg[0] 'node-1', got %v", capturedArgs[0])
	}
	if capturedArgs[1] != "company-1" {
		t.Fatalf("expected arg[1] 'company-1', got %v", capturedArgs[1])
	}
	// capability_profile should be JSON bytes
	capJSON, ok := capturedArgs[5].([]byte)
	if !ok {
		t.Fatalf("expected arg[5] to be []byte, got %T", capturedArgs[5])
	}
	if len(capJSON) == 0 {
		t.Fatal("expected non-empty capability_profile JSON")
	}
}

func TestPostgresSaveNodeExecError(t *testing.T) {
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, _ ...any) (sql.Result, error) {
			return nil, errors.New("db connection lost")
		},
	}
	store := NewPostgresExecStore(execDB)

	node := contractsnode.NodeRecord{NodeID: "node-1"}
	err := store.SaveNode(context.Background(), node)
	if err == nil {
		t.Fatal("expected error from SaveNode, got nil")
	}
	if err.Error() != "db connection lost" {
		t.Fatalf("expected 'db connection lost', got %q", err.Error())
	}
}

func TestPostgresGetNode(t *testing.T) {
	now := time.Now().UTC()
	capJSON := []byte(`{"capability_id":"cap-1","capability_kind":"llm"}`)

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, args ...any) RowScanner {
			if len(args) > 0 && args[0] != "node-1" {
				return &mockRowScanner{scanErr: sql.ErrNoRows}
			}
			return &mockRowScanner{
				values: []any{
					"node-1",          // node_id
					"company-1",       // company_id
					"agent",           // node_kind
					"hermes",          // adapter_type
					"Hermes Node",     // display_name
					capJSON,           // capability_profile
					"active",          // lifecycle_state
					"healthy",         // health_state
					now,               // last_heartbeat_at
					now,               // last_seen_at
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	node, err := store.GetNode(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if node.NodeID != "node-1" {
		t.Fatalf("expected NodeID 'node-1', got %q", node.NodeID)
	}
	if node.CapabilityProfile.CapabilityID != "cap-1" {
		t.Fatalf("expected CapabilityID 'cap-1', got %q", node.CapabilityProfile.CapabilityID)
	}
	if node.CapabilityProfile.CapabilityKind != "llm" {
		t.Fatalf("expected CapabilityKind 'llm', got %q", node.CapabilityProfile.CapabilityKind)
	}
}

func TestPostgresGetNodeNotFound(t *testing.T) {
	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{scanErr: sql.ErrNoRows}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetNode(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent node, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestPostgresGetNodeEmptyCapabilityProfile(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"node-1", "company-1", "agent", "hermes", "Node",
					[]byte{}, // empty capability_profile
					"active", "healthy", now, now,
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	node, err := store.GetNode(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if node.CapabilityProfile.CapabilityID != "" {
		t.Fatalf("expected empty CapabilityID for empty JSON, got %q", node.CapabilityProfile.CapabilityID)
	}
}

func TestPostgresGetNodeBadCapabilityProfileJSON(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"node-1", "company-1", "agent", "hermes", "Node",
					[]byte(`{invalid json`), // bad JSON
					"active", "healthy", now, now,
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetNode(context.Background(), "node-1")
	if err == nil {
		t.Fatal("expected error for bad capability_profile JSON, got nil")
	}
	if err.Error() == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestPostgresGetNodeScanError(t *testing.T) {
	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{scanErr: errors.New("scan failure")}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetNode(context.Background(), "node-1")
	if err == nil {
		t.Fatal("expected scan error, got nil")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore ListNodes tests
// ---------------------------------------------------------------------------

// mockDriverRows implements driver.Rows for use with database/sql/driver
// to create real *sql.Rows objects in tests.
type mockDriverRows struct {
	columns []string
	rows    [][]driver.Value
	index   int
}

func (m *mockDriverRows) Columns() []string { return m.columns }

func (m *mockDriverRows) Close() error { return nil }

func (m *mockDriverRows) Next(dest []driver.Value) error {
	if m.index >= len(m.rows) {
		return io.EOF // signals end of rows per database/sql/driver contract
	}
	row := m.rows[m.index]
	m.index++
	for i, v := range row {
		dest[i] = v
	}
	return nil
}

// mockDriver implements driver.Driver.
type mockDriver struct{}

func (m *mockDriver) Open(_ string) (driver.Conn, error) {
	return &mockConn{}, nil
}

// mockConn implements driver.Conn with a configurable Prepare.
type mockConn struct {
	prepared *mockStmt
}

func (m *mockConn) Prepare(_ string) (driver.Stmt, error) {
	if m.prepared != nil {
		return m.prepared, nil
	}
	return &mockStmt{}, nil
}

func (m *mockConn) Close() error { return nil }

func (m *mockConn) Begin() (driver.Tx, error) { return nil, nil }

// mockStmt implements driver.Stmt.
type mockStmt struct {
	driverRows *mockDriverRows
	execErr    error
}

func (m *mockStmt) Close() error { return nil }

func (m *mockStmt) NumInput() int { return -1 }

func (m *mockStmt) Exec(_ []driver.Value) (driver.Result, error) {
	if m.execErr != nil {
		return nil, m.execErr
	}
	return driver.ResultNoRows, nil
}

func (m *mockStmt) Query(_ []driver.Value) (driver.Rows, error) {
	if m.driverRows != nil {
		return m.driverRows, nil
	}
	return &mockDriverRows{}, nil
}

// openMockDB opens a *sql.DB backed by the mockDriver, registered under a
// unique name to avoid collisions when tests run in parallel.
var mockDBCounter int

func openMockDB() *sql.DB {
	name := fmt.Sprintf("mockdb-%d", mockDBCounter)
	mockDBCounter++
	sql.Register(name, &mockDriver{})
	db, _ := sql.Open(name, "")
	return db
}

// rowsFromDB creates real *sql.Rows from a *sql.DB by injecting mock data
// through the driver layer. The caller must call rows.Close().
func rowsFromDB(db *sql.DB, columns []string, data [][]driver.Value) (*sql.Rows, error) {
	conn, err := db.Conn(context.Background())
	if err != nil {
		return nil, fmt.Errorf("getting conn: %w", err)
	}

	// Inject the prepared statement with our mock rows into the connection.
	_ = conn.Raw(func(rawConn any) error {
		if mc, ok := rawConn.(*mockConn); ok {
			mc.prepared = &mockStmt{
				driverRows: &mockDriverRows{
					columns: columns,
					rows:    data,
				},
			}
		}
		return nil
	})

	rows, err := conn.QueryContext(context.Background(), "SELECT 1")
	if err != nil {
		conn.Close()
		return nil, err
	}
	return rows, nil
}

func TestPostgresListNodes(t *testing.T) {
	now := time.Now().UTC()
	capJSON1 := []byte(`{"capability_id":"cap-1","capability_kind":"llm"}`)
	capJSON2 := []byte(`{"capability_id":"cap-2","capability_kind":"tool"}`)

	columns := []string{
		"node_id", "company_id", "node_kind", "adapter_type", "display_name",
		"capability_profile", "lifecycle_state", "health_state",
		"last_heartbeat_at", "last_seen_at",
	}

	data := [][]driver.Value{
		{"node-1", "company-1", "agent", "hermes", "Node 1", capJSON1, "active", "healthy", now, now},
		{"node-2", "company-1", "agent", "hermes", "Node 2", capJSON2, "active", "healthy", now, now},
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, data)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	nodes, err := store.ListNodes(context.Background())
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
	if nodes[0].NodeID != "node-1" {
		t.Fatalf("expected first node ID 'node-1', got %q", nodes[0].NodeID)
	}
	if nodes[0].CapabilityProfile.CapabilityID != "cap-1" {
		t.Fatalf("expected first node CapabilityID 'cap-1', got %q", nodes[0].CapabilityProfile.CapabilityID)
	}
	if nodes[1].NodeID != "node-2" {
		t.Fatalf("expected second node ID 'node-2', got %q", nodes[1].NodeID)
	}
}

func TestPostgresListNodesEmpty(t *testing.T) {
	columns := []string{
		"node_id", "company_id", "node_kind", "adapter_type", "display_name",
		"capability_profile", "lifecycle_state", "health_state",
		"last_heartbeat_at", "last_seen_at",
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, nil)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	nodes, err := store.ListNodes(context.Background())
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 0 {
		t.Fatalf("expected 0 nodes, got %d", len(nodes))
	}
}

func TestPostgresListNodesBadCapabilityProfileJSON(t *testing.T) {
	now := time.Now().UTC()

	columns := []string{
		"node_id", "company_id", "node_kind", "adapter_type", "display_name",
		"capability_profile", "lifecycle_state", "health_state",
		"last_heartbeat_at", "last_seen_at",
	}

	data := [][]driver.Value{
		{"node-1", "company-1", "agent", "hermes", "Node 1", []byte(`{invalid`), "active", "healthy", now, now},
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, data)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err = store.ListNodes(context.Background())
	if err == nil {
		t.Fatal("expected error for bad capability_profile JSON in ListNodes, got nil")
	}
}

func TestPostgresListNodesQueryError(t *testing.T) {
	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return nil, errors.New("query failed")
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.ListNodes(context.Background())
	if err == nil {
		t.Fatal("expected error from ListNodes, got nil")
	}
	if err.Error() != "query failed" {
		t.Fatalf("expected 'query failed', got %q", err.Error())
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore DeleteNode tests
// ---------------------------------------------------------------------------

func TestPostgresDeleteNode(t *testing.T) {
	var capturedArgs []any
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, args ...any) (sql.Result, error) {
			capturedArgs = args
			return nil, nil
		},
	}
	store := NewPostgresExecStore(execDB)

	if err := store.DeleteNode(context.Background(), "node-1"); err != nil {
		t.Fatalf("DeleteNode returned error: %v", err)
	}
	if len(capturedArgs) != 1 || capturedArgs[0] != "node-1" {
		t.Fatalf("expected args ['node-1'], got %v", capturedArgs)
	}
}

func TestPostgresDeleteNodeError(t *testing.T) {
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, _ ...any) (sql.Result, error) {
			return nil, errors.New("delete failed")
		},
	}
	store := NewPostgresExecStore(execDB)

	err := store.DeleteNode(context.Background(), "node-1")
	if err == nil {
		t.Fatal("expected error from DeleteNode, got nil")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore SaveTask / GetTask tests
// ---------------------------------------------------------------------------

func TestPostgresSaveTask(t *testing.T) {
	var capturedArgs []any
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, args ...any) (sql.Result, error) {
			capturedArgs = args
			return nil, nil
		},
	}
	store := NewPostgresExecStore(execDB)

	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		CompanyID:       "company-1",
		OriginRequestID: "req-1",
		TaskType:        "analysis",
		TaskContext: contractsruntime.TaskContext{
			Goal:          "Analyze data",
			InputPayload:  map[string]any{"key": "val"},
			SourceSummary: "summary",
		},
		Constraints:      map[string]string{"timeout": "30s"},
		CurrentState:     "running",
		OwnerNodeID:      "node-1",
		MainAgentBinding: "hermes-1",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := store.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	// 12 positional args
	if len(capturedArgs) != 12 {
		t.Fatalf("expected 12 args, got %d", len(capturedArgs))
	}
	if capturedArgs[0] != "task-1" {
		t.Fatalf("expected arg[0] 'task-1', got %v", capturedArgs[0])
	}
	// task_context and constraints should be JSON bytes
	taskCtxJSON, ok := capturedArgs[5].([]byte)
	if !ok {
		t.Fatalf("expected arg[5] to be []byte, got %T", capturedArgs[5])
	}
	if len(taskCtxJSON) == 0 {
		t.Fatal("expected non-empty task_context JSON")
	}
	constraintsJSON, ok := capturedArgs[6].([]byte)
	if !ok {
		t.Fatalf("expected arg[6] to be []byte, got %T", capturedArgs[6])
	}
	if len(constraintsJSON) == 0 {
		t.Fatal("expected non-empty constraints JSON")
	}
}

func TestPostgresSaveTaskExecError(t *testing.T) {
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, _ ...any) (sql.Result, error) {
			return nil, errors.New("exec failed")
		},
	}
	store := NewPostgresExecStore(execDB)

	task := contractsruntime.RuntimeTask{TaskID: "task-1", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	err := store.SaveTask(context.Background(), task)
	if err == nil {
		t.Fatal("expected error from SaveTask, got nil")
	}
}

func TestPostgresGetTask(t *testing.T) {
	now := time.Now().UTC()
	taskCtxJSON := []byte(`{"goal":"Analyze data","input_payload":{"key":"val"},"source_summary":"summary"}`)
	constraintsJSON := []byte(`{"timeout":"30s"}`)

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, args ...any) RowScanner {
			if len(args) > 0 && args[0] != "task-1" {
				return &mockRowScanner{scanErr: sql.ErrNoRows}
			}
			return &mockRowScanner{
				values: []any{
					"task-1", "trace-1", "company-1", "req-1", "analysis",
					taskCtxJSON, constraintsJSON,
					"running", "node-1", "hermes-1",
					now, now,
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	task, err := store.GetTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if task.TaskID != "task-1" {
		t.Fatalf("expected TaskID 'task-1', got %q", task.TaskID)
	}
	if task.TaskContext.Goal != "Analyze data" {
		t.Fatalf("expected TaskContext.Goal 'Analyze data', got %q", task.TaskContext.Goal)
	}
	if task.Constraints["timeout"] != "30s" {
		t.Fatalf("expected Constraints timeout '30s', got %q", task.Constraints["timeout"])
	}
}

func TestPostgresGetTaskNotFound(t *testing.T) {
	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{scanErr: sql.ErrNoRows}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetTask(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent task, got nil")
	}
}

func TestPostgresGetTaskScanError(t *testing.T) {
	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{scanErr: errors.New("scan failure")}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected scan error, got nil")
	}
}

func TestPostgresGetTaskBadTaskContextJSON(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"task-1", "trace-1", "company-1", "req-1", "analysis",
					[]byte(`{invalid`), []byte(`{}`),
					"running", "node-1", "hermes-1",
					now, now,
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error for bad task_context JSON, got nil")
	}
}

func TestPostgresGetTaskBadConstraintsJSON(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"task-1", "trace-1", "company-1", "req-1", "analysis",
					[]byte(`{"goal":"g","input_payload":{},"source_summary":""}`), []byte(`{invalid`),
					"running", "node-1", "hermes-1",
					now, now,
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error for bad constraints JSON, got nil")
	}
}

func TestPostgresGetTaskEmptyJSONFields(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"task-1", "trace-1", "company-1", "req-1", "analysis",
					[]byte{}, // empty task_context
					[]byte{}, // empty constraints
					"running", "node-1", "hermes-1",
					now, now,
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	task, err := store.GetTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if task.TaskContext.Goal != "" {
		t.Fatalf("expected empty Goal for empty JSON, got %q", task.TaskContext.Goal)
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore SaveHandoff / GetHandoff tests
// ---------------------------------------------------------------------------

func TestPostgresSaveHandoff(t *testing.T) {
	var capturedArgs []any
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, args ...any) (sql.Result, error) {
			capturedArgs = args
			return nil, nil
		},
	}
	store := NewPostgresExecStore(execDB)

	now := time.Now().UTC()
	handoff := contractshandoff.HandoffRecord{
		HandoffID:      "ho-1",
		ParentTaskID:   "task-1",
		ChildTaskID:    "task-2",
		SourceNodeID:   "node-a",
		TargetNodeID:   "node-b",
		HandoffPackage: map[string]any{"context": "data"},
		HandoffState:   "submitted",
		CreatedAt:      now,
		ResultSummary:  "summary text",
	}

	if err := store.SaveHandoff(context.Background(), handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	// 10 positional args
	if len(capturedArgs) != 10 {
		t.Fatalf("expected 10 args, got %d", len(capturedArgs))
	}
	if capturedArgs[0] != "ho-1" {
		t.Fatalf("expected arg[0] 'ho-1', got %v", capturedArgs[0])
	}
	// handoff_package should be JSON bytes
	pkgJSON, ok := capturedArgs[5].([]byte)
	if !ok {
		t.Fatalf("expected arg[5] to be []byte, got %T", capturedArgs[5])
	}
	if len(pkgJSON) == 0 {
		t.Fatal("expected non-empty handoff_package JSON")
	}
}

func TestPostgresSaveHandoffExecError(t *testing.T) {
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, _ ...any) (sql.Result, error) {
			return nil, errors.New("exec failed")
		},
	}
	store := NewPostgresExecStore(execDB)

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "ho-1",
		ParentTaskID: "task-1",
		CreatedAt:    time.Now().UTC(),
	}
	err := store.SaveHandoff(context.Background(), handoff)
	if err == nil {
		t.Fatal("expected error from SaveHandoff, got nil")
	}
}

func TestPostgresGetHandoff(t *testing.T) {
	now := time.Now().UTC()
	pkgJSON := []byte(`{"context":"data"}`)

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, args ...any) RowScanner {
			if len(args) > 0 && args[0] != "ho-1" {
				return &mockRowScanner{scanErr: sql.ErrNoRows}
			}
			return &mockRowScanner{
				values: []any{
					"ho-1", "task-1", "task-2", "node-a", "node-b",
					pkgJSON, "submitted",
					now, (*time.Time)(nil), "summary",
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	h, err := store.GetHandoff(context.Background(), "ho-1")
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if h.HandoffID != "ho-1" {
		t.Fatalf("expected HandoffID 'ho-1', got %q", h.HandoffID)
	}
	if h.HandoffPackage["context"] != "data" {
		t.Fatalf("expected HandoffPackage context 'data', got %v", h.HandoffPackage["context"])
	}
}

func TestPostgresGetHandoffNotFound(t *testing.T) {
	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{scanErr: sql.ErrNoRows}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetHandoff(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent handoff, got nil")
	}
}

func TestPostgresGetHandoffBadPackageJSON(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"ho-1", "task-1", "task-2", "node-a", "node-b",
					[]byte(`{invalid`), "submitted",
					now, (*time.Time)(nil), "summary",
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetHandoff(context.Background(), "ho-1")
	if err == nil {
		t.Fatal("expected error for bad handoff_package JSON, got nil")
	}
}

func TestPostgresGetHandoffEmptyPackageJSON(t *testing.T) {
	now := time.Now().UTC()

	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{
				values: []any{
					"ho-1", "task-1", "task-2", "node-a", "node-b",
					[]byte{}, "submitted",
					now, (*time.Time)(nil), "summary",
				},
			}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	h, err := store.GetHandoff(context.Background(), "ho-1")
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if h.HandoffPackage != nil {
		t.Fatalf("expected nil HandoffPackage for empty JSON, got %v", h.HandoffPackage)
	}
}

func TestPostgresGetHandoffScanError(t *testing.T) {
	queryDB := &mockQueryDB{
		queryRowFn: func(_ context.Context, _ string, _ ...any) RowScanner {
			return &mockRowScanner{scanErr: errors.New("scan failure")}
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.GetHandoff(context.Background(), "ho-1")
	if err == nil {
		t.Fatal("expected scan error, got nil")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore ListHandoffsForTask tests
// ---------------------------------------------------------------------------

func TestPostgresListHandoffsForTaskQueryError(t *testing.T) {
	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return nil, errors.New("query failed")
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.ListHandoffsForTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error from ListHandoffsForTask, got nil")
	}
}

func TestPostgresListHandoffsForTask(t *testing.T) {
	now := time.Now().UTC()
	pkgJSON1 := []byte(`{"context":"data1"}`)
	pkgJSON2 := []byte(`{"context":"data2"}`)

	columns := []string{
		"handoff_id", "parent_task_id", "child_task_id", "source_node_id", "target_node_id",
		"handoff_package", "handoff_state", "created_at", "completed_at", "result_summary",
	}

	data := [][]driver.Value{
		{"ho-1", "task-1", "task-2", "node-a", "node-b", pkgJSON1, "submitted", now, nil, "summary1"},
		{"ho-2", "task-1", "task-3", "node-b", "node-c", pkgJSON2, "completed", now, now, "summary2"},
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, data)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	results, err := store.ListHandoffsForTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("ListHandoffsForTask returned error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 handoffs, got %d", len(results))
	}
	if results[0].HandoffID != "ho-1" {
		t.Fatalf("expected first HandoffID 'ho-1', got %q", results[0].HandoffID)
	}
	if results[0].HandoffPackage["context"] != "data1" {
		t.Fatalf("expected first HandoffPackage context 'data1', got %v", results[0].HandoffPackage["context"])
	}
}

func TestPostgresListHandoffsForTaskBadPackageJSON(t *testing.T) {
	now := time.Now().UTC()

	columns := []string{
		"handoff_id", "parent_task_id", "child_task_id", "source_node_id", "target_node_id",
		"handoff_package", "handoff_state", "created_at", "completed_at", "result_summary",
	}

	data := [][]driver.Value{
		{"ho-1", "task-1", "task-2", "node-a", "node-b", []byte(`{invalid`), "submitted", now, nil, ""},
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, data)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err = store.ListHandoffsForTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error for bad handoff_package JSON, got nil")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore AppendEvent tests
// ---------------------------------------------------------------------------

func TestPostgresAppendEvent(t *testing.T) {
	var capturedArgs []any
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, args ...any) (sql.Result, error) {
			capturedArgs = args
			return nil, nil
		},
	}
	store := NewPostgresExecStore(execDB)

	now := time.Now().UTC()
	event := contractsruntime.TaskEvent{
		EventID:   "evt-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		HandoffID: "ho-1",
		NodeID:    "node-1",
		EventType: "created",
		EventTime: now,
		Payload:   map[string]any{"key": "value"},
		Actor:     "system",
	}

	if err := store.AppendEvent(context.Background(), event); err != nil {
		t.Fatalf("AppendEvent returned error: %v", err)
	}

	// 9 positional args
	if len(capturedArgs) != 9 {
		t.Fatalf("expected 9 args, got %d", len(capturedArgs))
	}
	if capturedArgs[0] != "evt-1" {
		t.Fatalf("expected arg[0] 'evt-1', got %v", capturedArgs[0])
	}
	// payload should be JSON bytes
	payloadJSON, ok := capturedArgs[7].([]byte)
	if !ok {
		t.Fatalf("expected arg[7] to be []byte, got %T", capturedArgs[7])
	}
	if len(payloadJSON) == 0 {
		t.Fatal("expected non-empty payload JSON")
	}
}

func TestPostgresAppendEventExecError(t *testing.T) {
	execDB := &mockExecDB{
		execFn: func(_ context.Context, _ string, _ ...any) (sql.Result, error) {
			return nil, errors.New("exec failed")
		},
	}
	store := NewPostgresExecStore(execDB)

	event := contractsruntime.TaskEvent{
		EventID:   "evt-1",
		TaskID:    "task-1",
		EventType: "created",
		EventTime: time.Now().UTC(),
	}
	err := store.AppendEvent(context.Background(), event)
	if err == nil {
		t.Fatal("expected error from AppendEvent, got nil")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore QueryEvents tests
// ---------------------------------------------------------------------------

func TestPostgresQueryEventsQueryError(t *testing.T) {
	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return nil, errors.New("query failed")
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err := store.QueryEvents(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error from QueryEvents, got nil")
	}
}

func TestPostgresQueryEvents(t *testing.T) {
	now := time.Now().UTC()
	payloadJSON1 := []byte(`{"from":"created","to":"running"}`)
	payloadJSON2 := []byte(`{"from":"running","to":"completed"}`)

	columns := []string{
		"event_id", "trace_id", "task_id", "handoff_id", "node_id",
		"event_type", "event_time", "payload", "actor",
	}

	data := [][]driver.Value{
		{"evt-1", "trace-1", "task-1", "ho-1", "node-1", "created", now, payloadJSON1, "system"},
		{"evt-2", "trace-1", "task-1", "", "node-1", "assigned", now, payloadJSON2, "orchestrator"},
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, data)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	events, err := store.QueryEvents(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].EventID != "evt-1" {
		t.Fatalf("expected first EventID 'evt-1', got %q", events[0].EventID)
	}
	if events[0].Payload["from"] != "created" {
		t.Fatalf("expected first Payload from 'created', got %v", events[0].Payload["from"])
	}
}

func TestPostgresQueryEventsEmpty(t *testing.T) {
	columns := []string{
		"event_id", "trace_id", "task_id", "handoff_id", "node_id",
		"event_type", "event_time", "payload", "actor",
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, nil)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	events, err := store.QueryEvents(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0 events, got %d", len(events))
	}
}

func TestPostgresQueryEventsBadPayloadJSON(t *testing.T) {
	now := time.Now().UTC()

	columns := []string{
		"event_id", "trace_id", "task_id", "handoff_id", "node_id",
		"event_type", "event_time", "payload", "actor",
	}

	data := [][]driver.Value{
		{"evt-1", "trace-1", "task-1", "", "node-1", "created", now, []byte(`{invalid`), "system"},
	}

	db := openMockDB()
	defer db.Close()

	rows, err := rowsFromDB(db, columns, data)
	if err != nil {
		t.Fatalf("rowsFromDB returned error: %v", err)
	}

	queryDB := &mockQueryDB{
		queryFn: func(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
			return rows, nil
		},
	}
	store := NewPostgresQueryStore(queryDB)

	_, err = store.QueryEvents(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error for bad payload JSON, got nil")
	}
}

// ---------------------------------------------------------------------------
// PostgresStateStore compile-time interface check
// ---------------------------------------------------------------------------

func TestPostgresStateStoreImplementsStateStore(t *testing.T) {
	// This is already checked at compile time via the var _ declaration,
	// but we explicitly verify here for test coverage.
	var _ StateStore = (*PostgresStateStore)(nil)
}


// ---------------------------------------------------------------------------
// MemoryStateStore governance tests
// ---------------------------------------------------------------------------

func TestMemorySaveGovernanceRecord(t *testing.T) {
	store := NewMemoryStateStore()
	now := time.Now().UTC()
	record := contractsgovernance.GovernanceRecord{
		RecordID:   "gov-1",
		Action:     "node_isolate",
		TargetType: "node",
		TargetID:   "node-1",
		Actor:      "admin",
		Status:     "proposed",
		Reason:     "health check failed",
		ProposedAt: now,
	}

	if err := store.SaveGovernanceRecord(context.Background(), record); err != nil {
		t.Fatalf("SaveGovernanceRecord returned error: %v", err)
	}

	records, err := store.ListGovernanceRecords(context.Background())
	if err != nil {
		t.Fatalf("ListGovernanceRecords returned error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].RecordID != "gov-1" {
		t.Fatalf("expected RecordID gov-1, got %q", records[0].RecordID)
	}
	if records[0].Action != "node_isolate" {
		t.Fatalf("expected Action node_isolate, got %q", records[0].Action)
	}
	if records[0].TargetType != "node" {
		t.Fatalf("expected TargetType node, got %q", records[0].TargetType)
	}
}

func TestMemoryListGovernanceRecordsEmpty(t *testing.T) {
	store := NewMemoryStateStore()
	records, err := store.ListGovernanceRecords(context.Background())
	if err != nil {
		t.Fatalf("ListGovernanceRecords returned error: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected 0 records, got %d", len(records))
	}
}

func TestMemorySaveGovernanceRecordOverwrite(t *testing.T) {
	store := NewMemoryStateStore()
	now := time.Now().UTC()
	record := contractsgovernance.GovernanceRecord{
		RecordID:   "gov-1",
		Action:     "install",
		TargetType: "install",
		TargetID:   "pkg-1",
		Actor:      "admin",
		Status:     "proposed",
		ProposedAt: now,
	}
	if err := store.SaveGovernanceRecord(context.Background(), record); err != nil {
		t.Fatalf("SaveGovernanceRecord returned error: %v", err)
	}

	// overwrite with different action
	record2 := contractsgovernance.GovernanceRecord{
		RecordID:   "gov-1",
		Action:     "rollback",
		TargetType: "install",
		TargetID:   "pkg-1",
		Actor:      "admin",
		Status:     "approved",
		ProposedAt: now,
	}
	if err := store.SaveGovernanceRecord(context.Background(), record2); err != nil {
		t.Fatalf("SaveGovernanceRecord (2nd) returned error: %v", err)
	}

	records, err := store.ListGovernanceRecords(context.Background())
	if err != nil {
		t.Fatalf("ListGovernanceRecords returned error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record after overwrite, got %d", len(records))
	}
	if records[0].Action != "rollback" {
		t.Fatalf("expected Action rollback after overwrite, got %q", records[0].Action)
	}
}

// ---------------------------------------------------------------------------
// MemoryStateStore MetaMemberConfig tests
// ---------------------------------------------------------------------------

func TestMemorySaveAndGetMetaMemberConfig(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()

	config := map[string]any{"health_check_interval": "30s", "auto_approve": map[string]any{"drain": true}}
	if err := s.SaveMetaMemberConfig(ctx, "watchdog", config); err != nil {
		t.Fatalf("SaveMetaMemberConfig failed: %v", err)
	}

	got, err := s.GetMetaMemberConfig(ctx, "watchdog")
	if err != nil {
		t.Fatalf("GetMetaMemberConfig failed: %v", err)
	}
	if got["health_check_interval"] != "30s" {
		t.Errorf("expected 30s, got %v", got["health_check_interval"])
	}
}

func TestMemoryGetMetaMemberConfigNotFound(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()

	_, err := s.GetMetaMemberConfig(ctx, "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent role")
	}
}

func TestMemorySaveMetaMemberConfigOverwrite(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()

	s.SaveMetaMemberConfig(ctx, "curator", map[string]any{"key": "v1"})
	s.SaveMetaMemberConfig(ctx, "curator", map[string]any{"key": "v2"})

	got, _ := s.GetMetaMemberConfig(ctx, "curator")
	if got["key"] != "v2" {
		t.Errorf("expected v2 after overwrite, got %v", got["key"])
	}
}

// ---------------------------------------------------------------------------
// MemoryStateStore Workflow tests
// ---------------------------------------------------------------------------

func TestMemorySaveAndGetWorkflowTemplate(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()
	tpl := contractswf.WorkflowTemplate{ID: "wf-1", Name: "test", Version: "1.0.0", Status: contractswf.TemplateStatusDraft, Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}}
	if err := s.SaveWorkflowTemplate(ctx, tpl); err != nil {
		t.Fatalf("SaveWorkflowTemplate: %v", err)
	}
	got, err := s.GetWorkflowTemplate(ctx, "wf-1")
	if err != nil {
		t.Fatalf("GetWorkflowTemplate: %v", err)
	}
	if got.Name != "test" {
		t.Errorf("expected test, got %s", got.Name)
	}
}

func TestMemoryListWorkflowTemplatesFiltered(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()
	s.SaveWorkflowTemplate(ctx, contractswf.WorkflowTemplate{ID: "wf-1", Name: "a", Version: "1.0", Status: contractswf.TemplateStatusDraft})
	s.SaveWorkflowTemplate(ctx, contractswf.WorkflowTemplate{ID: "wf-2", Name: "b", Version: "1.0", Status: contractswf.TemplateStatusActive})
	filtered, _ := s.ListWorkflowTemplatesFiltered(ctx, "active")
	if len(filtered) != 1 {
		t.Errorf("expected 1 active template, got %d", len(filtered))
	}
}

func TestMemorySaveAndGetWorkflowInstance(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()
	inst := contractswf.WorkflowInstance{ID: "wfi-1", TemplateID: "wf-1", TemplateVer: "1.0", Status: contractswf.InstanceStatusRunning}
	if err := s.SaveWorkflowInstance(ctx, inst); err != nil {
		t.Fatalf("SaveWorkflowInstance: %v", err)
	}
	got, err := s.GetWorkflowInstance(ctx, "wfi-1")
	if err != nil {
		t.Fatalf("GetWorkflowInstance: %v", err)
	}
	if got.TemplateID != "wf-1" {
		t.Errorf("expected wf-1, got %s", got.TemplateID)
	}
}

// ---------------------------------------------------------------------------
// MemoryStateStore AdmissionReport tests
// ---------------------------------------------------------------------------

func TestMemorySaveAndGetAdmissionReport(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()
	report := contractsadmission.AdmissionReport{ID: "adm-1", AgentName: "test-agent", Source: "github.com/test/agent", Status: contractsadmission.StatusPending}
	if err := s.SaveAdmissionReport(ctx, report); err != nil {
		t.Fatalf("SaveAdmissionReport: %v", err)
	}
	got, err := s.GetAdmissionReport(ctx, "adm-1")
	if err != nil {
		t.Fatalf("GetAdmissionReport: %v", err)
	}
	if got.AgentName != "test-agent" {
		t.Errorf("expected test-agent, got %s", got.AgentName)
	}
}

func TestMemoryListAdmissionReports(t *testing.T) {
	s := NewMemoryStateStore()
	ctx := context.Background()
	s.SaveAdmissionReport(ctx, contractsadmission.AdmissionReport{ID: "adm-a", AgentName: "a", Source: "github.com/a", Status: contractsadmission.StatusPending})
	s.SaveAdmissionReport(ctx, contractsadmission.AdmissionReport{ID: "adm-b", AgentName: "b", Source: "github.com/b", Status: contractsadmission.StatusApproved})
	reports, _ := s.ListAdmissionReports(ctx)
	if len(reports) != 2 {
		t.Errorf("expected 2 reports, got %d", len(reports))
	}
}