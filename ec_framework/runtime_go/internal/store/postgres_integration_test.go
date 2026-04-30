//go:build postgres_integration

package store

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"

	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractspkg "ec-framework/ec_framework/runtime_go/contracts/pkg"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
)

func pgDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres@localhost:5432/ec_framework?sslmode=disable"
	}
	return dsn
}

// pgDBAdapter wraps *sql.DB to match PostgresQueryDB's QueryRowContext signature.
type pgDBAdapter struct {
	*sql.DB
}

func (a *pgDBAdapter) QueryRowContext(ctx context.Context, query string, args ...any) RowScanner {
	return a.DB.QueryRowContext(ctx, query, args...)
}

func openPG(t *testing.T) *PostgresStateStore {
	t.Helper()
	db, err := sql.Open("postgres", pgDSN(t))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping: %v", err)
	}
	return NewPostgresStateStore(&pgDBAdapter{DB: db})
}

func cleanTables(t *testing.T, db *PostgresStateStore) {
	t.Helper()
	execDB, ok := db.execDB.(interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	})
	if !ok {
		t.Fatal("execDB does not support ExecContext")
	}
	tables := []string{
		"meta_member_configs",
			"package_versions", "packages",
		"workflow_instances", "workflow_templates",
		"audit_events",
		"governance_records", "governance_events",
		"install_records",
		"task_events", "handoffs", "tasks", "nodes",
		"admission_reports",
	}
	for _, tbl := range tables {
		_, _ = execDB.ExecContext(context.Background(), "DELETE FROM "+tbl)
	}
}

// ---------------------------------------------------------------------------
// Nodes
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetNode(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	node := contractsnode.NodeRecord{
		NodeID:          "pg-node-1",
		CompanyID:       "company-a",
		NodeKind:        "agent",
		AdapterType:     "hermes",
		DisplayName:     "PG Hermes",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-llm",
			CapabilityKind: "llm",
		},
		LifecycleState:  "active",
		HealthState:     "healthy",
		LastHeartbeatAt: &now,
		LastSeenAt:      &now,
	}
	if err := pg.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode: %v", err)
	}

	got, err := pg.GetNode(ctx, "pg-node-1")
	if err != nil {
		t.Fatalf("GetNode: %v", err)
	}
	if got.NodeID != "pg-node-1" {
		t.Fatalf("expected NodeID pg-node-1, got %q", got.NodeID)
	}
	if got.CapabilityProfile.CapabilityID != "cap-llm" {
		t.Fatalf("expected CapabilityID cap-llm, got %q", got.CapabilityProfile.CapabilityID)
	}
}

func TestPG_ListNodeAndFiltered(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	nodes := []contractsnode.NodeRecord{
		{NodeID: "n1", CompanyID: "c1", NodeKind: "agent", AdapterType: "h", DisplayName: "N1", LifecycleState: "active", HealthState: "healthy"},
		{NodeID: "n2", CompanyID: "c1", NodeKind: "agent", AdapterType: "h", DisplayName: "N2", LifecycleState: "active", HealthState: "degraded"},
		{NodeID: "n3", CompanyID: "c1", NodeKind: "agent", AdapterType: "h", DisplayName: "N3", LifecycleState: "inactive", HealthState: "healthy"},
	}
	for _, n := range nodes {
		if err := pg.SaveNode(ctx, n); err != nil {
			t.Fatalf("SaveNode(%q): %v", n.NodeID, err)
		}
	}

	all, err := pg.ListNodes(ctx)
	if err != nil {
		t.Fatalf("ListNodes: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(all))
	}

	filtered, err := pg.ListNodesFiltered(ctx, "active", "")
	if err != nil {
		t.Fatalf("ListNodesFiltered: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("expected 2 active nodes, got %d", len(filtered))
	}
}

func TestPG_DeleteNode(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	node := contractsnode.NodeRecord{NodeID: "del-node", CompanyID: "c1", NodeKind: "agent", AdapterType: "h", DisplayName: "Del", LifecycleState: "active", HealthState: "healthy", LastHeartbeatAt: &now, LastSeenAt: &now}
	if err := pg.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode: %v", err)
	}
	if err := pg.DeleteNode(ctx, "del-node"); err != nil {
		t.Fatalf("DeleteNode: %v", err)
	}
	_, err := pg.GetNode(ctx, "del-node")
	if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows after delete, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Tasks
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetTask(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "pg-task-1",
		TraceID:         "trace-1",
		CompanyID:       "company-a",
		OriginRequestID: "req-1",
		TaskType:        "test",
		TaskContext: contractsruntime.TaskContext{
			InputPayload: map[string]any{"msg": "hello"},
		},
		CurrentState: "created",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := pg.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask: %v", err)
	}

	got, err := pg.GetTask(ctx, "pg-task-1")
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if got.TaskContext.InputPayload["msg"] != "hello" {
		t.Fatalf("expected input_payload.msg = hello, got %v", got.TaskContext.InputPayload["msg"])
	}
}

func TestPG_ListTasksAndFiltered(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	tasks := []contractsruntime.RuntimeTask{
		{TaskID: "t1", TraceID: "tr1", CompanyID: "c1", OriginRequestID: "r1", TaskType: "type-a", CurrentState: "created", CreatedAt: now, UpdatedAt: now},
		{TaskID: "t2", TraceID: "tr2", CompanyID: "c1", OriginRequestID: "r2", TaskType: "type-a", CurrentState: "dispatched", CreatedAt: now, UpdatedAt: now},
		{TaskID: "t3", TraceID: "tr3", CompanyID: "c1", OriginRequestID: "r3", TaskType: "type-b", CurrentState: "completed", CreatedAt: now, UpdatedAt: now},
	}
	for _, tk := range tasks {
		if err := pg.SaveTask(ctx, tk); err != nil {
			t.Fatalf("SaveTask(%q): %v", tk.TaskID, err)
		}
	}

	all, err := pg.ListTasks(ctx)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(all))
	}

	filtered, err := pg.ListTasksFiltered(ctx, "completed", 0, 0)
	if err != nil {
		t.Fatalf("ListTasksFiltered: %v", err)
	}
	if len(filtered) != 1 {
		t.Fatalf("expected 1 completed task, got %d", len(filtered))
	}
	if filtered[0].TaskID != "t3" {
		t.Fatalf("expected t3, got %q", filtered[0].TaskID)
	}
}

// ---------------------------------------------------------------------------
// Handoffs
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetHandoff(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	ho := contractshandoff.HandoffRecord{
		HandoffID:     "ho-1",
		ParentTaskID:  "task-1",
		SourceNodeID:  "node-a",
		TargetNodeID:  "node-b",
		HandoffState:  "initiated",
		CreatedAt:     now,
	}
	if err := pg.SaveHandoff(ctx, ho); err != nil {
		t.Fatalf("SaveHandoff: %v", err)
	}

	got, err := pg.GetHandoff(ctx, "ho-1")
	if err != nil {
		t.Fatalf("GetHandoff: %v", err)
	}
	if got.HandoffID != "ho-1" {
		t.Fatalf("expected ho-1, got %q", got.HandoffID)
	}
}

func TestPG_ListHandoffsForTask(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	handoffs := []contractshandoff.HandoffRecord{
		{HandoffID: "h1", ParentTaskID: "task-x", SourceNodeID: "n1", TargetNodeID: "n2", HandoffState: "initiated", CreatedAt: now},
		{HandoffID: "h2", ParentTaskID: "task-x", SourceNodeID: "n2", TargetNodeID: "n3", HandoffState: "completed", CreatedAt: now},
	}
	for _, h := range handoffs {
		if err := pg.SaveHandoff(ctx, h); err != nil {
			t.Fatalf("SaveHandoff(%q): %v", h.HandoffID, err)
		}
	}

	got, err := pg.ListHandoffsForTask(ctx, "task-x")
	if err != nil {
		t.Fatalf("ListHandoffsForTask: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 handoffs, got %d", len(got))
	}
}

// ---------------------------------------------------------------------------
// Events
// ---------------------------------------------------------------------------

func TestPG_AppendAndQueryEvents(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	evt := contractsruntime.TaskEvent{
		EventID:   "evt-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "task_created",
		EventTime: now,
		Actor:     "system",
	}
	if err := pg.AppendEvent(ctx, evt); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}

	events, err := pg.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].EventID != "evt-1" {
		t.Fatalf("expected evt-1, got %q", events[0].EventID)
	}
}

// ---------------------------------------------------------------------------
// Install Records
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetInstallRecord(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	rec := contractsinstall.InstallRecord{
		InstallID:      "inst-1",
		PackageRef:     "pkg-a@1.0",
		TargetNodeID:   "node-1",
		ExecutionState: "pending",
		CreatedAt:      now,
	}
	if err := pg.SaveInstallRecord(ctx, rec); err != nil {
		t.Fatalf("SaveInstallRecord: %v", err)
	}

	got, err := pg.GetInstallRecord(ctx, "inst-1")
	if err != nil {
		t.Fatalf("GetInstallRecord: %v", err)
	}
	if got.InstallID != "inst-1" {
		t.Fatalf("expected inst-1, got %q", got.InstallID)
	}
}

func TestPG_ListInstallRecordsAndFiltered(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	recs := []contractsinstall.InstallRecord{
		{InstallID: "i1", PackageRef: "p@1", TargetNodeID: "n1", ExecutionState: "pending", CreatedAt: now},
		{InstallID: "i2", PackageRef: "p@2", TargetNodeID: "n1", ExecutionState: "completed", CreatedAt: now},
		{InstallID: "i3", PackageRef: "p@3", TargetNodeID: "n2", ExecutionState: "failed", CreatedAt: now},
	}
	for _, r := range recs {
		if err := pg.SaveInstallRecord(ctx, r); err != nil {
			t.Fatalf("SaveInstallRecord(%q): %v", r.InstallID, err)
		}
	}

	all, err := pg.ListInstallRecords(ctx)
	if err != nil {
		t.Fatalf("ListInstallRecords: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 install records, got %d", len(all))
	}

	filtered, err := pg.ListInstallRecordsFiltered(ctx, "completed", "", 0, 0)
	if err != nil {
		t.Fatalf("ListInstallRecordsFiltered: %v", err)
	}
	if len(filtered) != 1 {
		t.Fatalf("expected 1 completed install, got %d", len(filtered))
	}
}

// ---------------------------------------------------------------------------
// Governance Records
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetGovernanceRecord(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	rec := contractsgovernance.GovernanceRecord{
		RecordID:   "gov-1",
		Action:     "node_drain",
		TargetType: "node",
		TargetID:   "node-1",
		Actor:      "admin",
		Status:     "proposed",
		ProposedAt: now,
	}
	if err := pg.SaveGovernanceRecord(ctx, rec); err != nil {
		t.Fatalf("SaveGovernanceRecord: %v", err)
	}

	got, err := pg.GetGovernanceRecord(ctx, "gov-1")
	if err != nil {
		t.Fatalf("GetGovernanceRecord: %v", err)
	}
	if got.RecordID != "gov-1" {
		t.Fatalf("expected gov-1, got %q", got.RecordID)
	}
}

func TestPG_ListGovernanceRecordsAndFiltered(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	recs := []contractsgovernance.GovernanceRecord{
		{RecordID: "g1", Action: "drain", TargetType: "node", TargetID: "n1", Actor: "a1", Status: "proposed", ProposedAt: now},
		{RecordID: "g2", Action: "drain", TargetType: "node", TargetID: "n2", Actor: "a2", Status: "approved", ProposedAt: now},
		{RecordID: "g3", Action: "replace", TargetType: "node", TargetID: "n3", Actor: "a3", Status: "rejected", ProposedAt: now},
	}
	for _, r := range recs {
		if err := pg.SaveGovernanceRecord(ctx, r); err != nil {
			t.Fatalf("SaveGovernanceRecord(%q): %v", r.RecordID, err)
		}
	}

	all, err := pg.ListGovernanceRecords(ctx)
	if err != nil {
		t.Fatalf("ListGovernanceRecords: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 governance records, got %d", len(all))
	}

	filtered, err := pg.ListGovernanceRecordsFiltered(ctx, "drain", "")
	if err != nil {
		t.Fatalf("ListGovernanceRecordsFiltered: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("expected 2 drain records, got %d", len(filtered))
	}
}

// ---------------------------------------------------------------------------
// Audit Events
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetAuditEvent(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	evt := contractsaudit.AuditEvent{
		EventID:    "audit-1",
		EventType:  "governance_proposed",
		Actor:      "admin",
		TargetType: "governance_record",
		TargetID:   "gov-1",
		Timestamp:  now,
	}
	if err := pg.SaveAuditEvent(ctx, evt); err != nil {
		t.Fatalf("SaveAuditEvent: %v", err)
	}

	got, err := pg.GetAuditEvent(ctx, "audit-1")
	if err != nil {
		t.Fatalf("GetAuditEvent: %v", err)
	}
	if got.EventID != "audit-1" {
		t.Fatalf("expected audit-1, got %q", got.EventID)
	}
}

func TestPG_ListAuditEvents(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	evts := []contractsaudit.AuditEvent{
		{EventID: "ae1", EventType: "create", Actor: "a", TargetType: "node", TargetID: "n1", Timestamp: now},
		{EventID: "ae2", EventType: "delete", Actor: "b", TargetType: "node", TargetID: "n2", Timestamp: now},
	}
	for _, e := range evts {
		if err := pg.SaveAuditEvent(ctx, e); err != nil {
			t.Fatalf("SaveAuditEvent(%q): %v", e.EventID, err)
		}
	}

	all, err := pg.ListAuditEvents(ctx)
	if err != nil {
		t.Fatalf("ListAuditEvents: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 audit events, got %d", len(all))
	}
}

// ---------------------------------------------------------------------------
// Packages
// ---------------------------------------------------------------------------

func TestPG_SaveAndGetPackage(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	pkg := contractspkg.PackageRecord{
		Name:          "my-package",
		LatestVersion: "1.0.0",
		Description:   "Test package",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := pg.SavePackage(ctx, pkg); err != nil {
		t.Fatalf("SavePackage: %v", err)
	}

	got, err := pg.GetPackage(ctx, "my-package")
	if err != nil {
		t.Fatalf("GetPackage: %v", err)
	}
	if got.Name != "my-package" {
		t.Fatalf("expected my-package, got %q", got.Name)
	}
}

func TestPG_ListPackages(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	pkgs := []contractspkg.PackageRecord{
		{Name: "pkg-a", LatestVersion: "1.0", Description: "A", CreatedAt: now, UpdatedAt: now},
		{Name: "pkg-b", LatestVersion: "2.0", Description: "B", CreatedAt: now, UpdatedAt: now},
	}
	for _, p := range pkgs {
		if err := pg.SavePackage(ctx, p); err != nil {
			t.Fatalf("SavePackage(%q): %v", p.Name, err)
		}
	}

	all, err := pg.ListPackages(ctx)
	if err != nil {
		t.Fatalf("ListPackages: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 packages, got %d", len(all))
	}
}

func TestPG_SaveAndGetPackageVersion(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	pv := contractspkg.PackageVersion{
		Name:     "my-package",
		Version:  "1.0.0",
		Checksum: "abc123",
		Manifest: contractsinstall.PackageManifest{
			Name:    "my-package",
			Version: "1.0.0",
		},
		Compatible: true,
		CreatedAt:  now,
	}
	if err := pg.SavePackageVersion(ctx, pv); err != nil {
		t.Fatalf("SavePackageVersion: %v", err)
	}

	got, err := pg.GetPackageVersion(ctx, "my-package", "1.0.0")
	if err != nil {
		t.Fatalf("GetPackageVersion: %v", err)
	}
	if got.Version != "1.0.0" {
		t.Fatalf("expected version 1.0.0, got %q", got.Version)
	}
}

func TestPG_ListPackageVersions(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	now := time.Now().UTC()
	pvs := []contractspkg.PackageVersion{
		{Name: "pkg-a", Version: "1.0", Compatible: true, CreatedAt: now},
		{Name: "pkg-a", Version: "2.0", Compatible: false, CreatedAt: now},
	}
	for _, pv := range pvs {
		if err := pg.SavePackageVersion(ctx, pv); err != nil {
			t.Fatalf("SavePackageVersion(%q): %v", pv.Version, err)
		}
	}

	all, err := pg.ListPackageVersions(ctx, "pkg-a")
	if err != nil {
		t.Fatalf("ListPackageVersions: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 versions, got %d", len(all))
	}
}

// ---------------------------------------------------------------------------
// Edge cases
// ---------------------------------------------------------------------------

func TestPG_GetNodeNotFound(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	_, err := pg.GetNode(ctx, "nonexistent")
	if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestPG_GetTaskNotFound(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	_, err := pg.GetTask(ctx, "nonexistent")
	if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestPG_ListNodesEmpty(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	nodes, err := pg.ListNodes(ctx)
	if err != nil {
		t.Fatalf("ListNodes: %v", err)
	}
	if len(nodes) != 0 {
		t.Fatalf("expected empty list, got %d", len(nodes))
	}
}

func TestPG_ListTasksEmpty(t *testing.T) {
	pg := openPG(t)
	cleanTables(t, pg)
	ctx := context.Background()

	tasks, err := pg.ListTasks(ctx)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected empty list, got %d", len(tasks))
	}
}
