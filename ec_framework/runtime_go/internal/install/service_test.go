package install

import (
	"context"
	"testing"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestServiceInstallHappyPath(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest := contractsinstall.PackageManifest{
		Name:    "test-pkg",
		Version: "1.0.0",
		InstallSteps: []contractsinstall.InstallStep{
			{Name: "copy-files", Type: "copy"},
		},
	}
	record, err := svc.Install(context.Background(), manifest, "hermes-node")
	if err != nil {
		t.Fatalf("Install returned error: %v", err)
	}
	if record.ExecutionState != "completed" {
		t.Errorf("ExecutionState = %q, want %q", record.ExecutionState, "completed")
	}
	if record.InstallResult == nil || !record.InstallResult.Success {
		t.Fatal("expected successful install result")
	}
	if record.TargetNodeID != "hermes-node" {
		t.Errorf("TargetNodeID = %q, want %q", record.TargetNodeID, "hermes-node")
	}
	if record.CompletedAt == nil {
		t.Fatal("expected CompletedAt to be set")
	}
}

func TestServiceInstallCompatibilityFail(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest := contractsinstall.PackageManifest{
		Name:    "incompatible-pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			RuntimeVersion: "99.0.0",
		},
	}
	record, err := svc.Install(context.Background(), manifest, "hermes-node")
	if err != nil {
		t.Fatalf("Install returned error: %v", err)
	}
	if record.ExecutionState != "compatibility_failed" {
		t.Errorf("ExecutionState = %q, want %q", record.ExecutionState, "compatibility_failed")
	}
	if record.InstallResult == nil || record.InstallResult.Success {
		t.Fatal("expected failed install result for compatibility failure")
	}
}

func TestServiceInstallExecuteFailTriggersRollback(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest := contractsinstall.PackageManifest{
		Name:    "failing-pkg",
		Version: "1.0.0",
		InstallSteps: []contractsinstall.InstallStep{
			{Type: "copy"},
		},
	}
	record, err := svc.Install(context.Background(), manifest, "hermes-node")
	if err != nil {
		t.Fatalf("Install returned error: %v", err)
	}
	if record.ExecutionState != "rolled_back" {
		t.Errorf("ExecutionState = %q, want %q", record.ExecutionState, "rolled_back")
	}
	if record.RollbackResult == nil || !record.RollbackResult.Success {
		t.Fatal("expected successful rollback result")
	}
}

func TestServiceGetRecord(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest := contractsinstall.PackageManifest{
		Name:    "queryable-pkg",
		Version: "1.0.0",
	}
	record, err := svc.Install(context.Background(), manifest, "hermes-node")
	if err != nil {
		t.Fatalf("Install returned error: %v", err)
	}
	fetched, err := svc.GetRecord(context.Background(), record.InstallID)
	if err != nil {
		t.Fatalf("GetRecord returned error: %v", err)
	}
	if fetched.InstallID != record.InstallID {
		t.Errorf("InstallID = %q, want %q", fetched.InstallID, record.InstallID)
	}
	if fetched.PackageRef != "queryable-pkg@1.0.0" {
		t.Errorf("PackageRef = %q, want %q", fetched.PackageRef, "queryable-pkg@1.0.0")
	}
}

func TestServiceGetRecordNotFound(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	_, err := svc.GetRecord(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent record")
	}
}

func TestServiceListRecords(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest1 := contractsinstall.PackageManifest{Name: "pkg-a", Version: "1.0.0"}
	manifest2 := contractsinstall.PackageManifest{Name: "pkg-b", Version: "2.0.0"}
	if _, err := svc.Install(context.Background(), manifest1, "node-1"); err != nil {
		t.Fatalf("Install pkg-a returned error: %v", err)
	}
	if _, err := svc.Install(context.Background(), manifest2, "node-2"); err != nil {
		t.Fatalf("Install pkg-b returned error: %v", err)
	}
	records, err := svc.ListRecords(context.Background())
	if err != nil {
		t.Fatalf("ListRecords returned error: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
}

func TestServiceRollbackHappyPath(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest := contractsinstall.PackageManifest{
		Name:    "rollbackable-pkg",
		Version: "1.0.0",
	}
	record, err := svc.Install(context.Background(), manifest, "hermes-node")
	if err != nil {
		t.Fatalf("Install returned error: %v", err)
	}

	rb, err := svc.Rollback(context.Background(), record.InstallID)
	if err != nil {
		t.Fatalf("Rollback returned error: %v", err)
	}
	if rb.ExecutionState != "rolled_back" {
		t.Errorf("ExecutionState = %q, want %q", rb.ExecutionState, "rolled_back")
	}
	if rb.RollbackResult == nil {
		t.Fatal("expected RollbackResult to be set")
	}
	if !rb.RollbackResult.Success {
		t.Errorf("expected successful rollback")
	}
}

func TestServiceRollbackAlreadyRolledBack(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	manifest := contractsinstall.PackageManifest{
		Name:    "double-rollback-pkg",
		Version: "1.0.0",
	}
	record, err := svc.Install(context.Background(), manifest, "hermes-node")
	if err != nil {
		t.Fatalf("Install returned error: %v", err)
	}

	_, err = svc.Rollback(context.Background(), record.InstallID)
	if err != nil {
		t.Fatalf("first Rollback returned error: %v", err)
	}

	_, err = svc.Rollback(context.Background(), record.InstallID)
	if err == nil {
		t.Fatal("expected error for already rolled back")
	}
}

func TestServiceRollbackNotFound(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	_, err := svc.Rollback(context.Background(), "nonexistent-install-id")
	if err == nil {
		t.Fatal("expected error for nonexistent install")
	}
}

func TestServiceListRecordsWithNodeFilter(t *testing.T) {
	store := internalstore.NewMemoryStateStore()
	svc := NewService(store)
	m1 := contractsinstall.PackageManifest{Name: "pkg-a", Version: "1.0.0"}
	m2 := contractsinstall.PackageManifest{Name: "pkg-b", Version: "2.0.0"}
	m3 := contractsinstall.PackageManifest{Name: "pkg-c", Version: "3.0.0"}
	if _, err := svc.Install(context.Background(), m1, "node-1"); err != nil {
		t.Fatalf("Install pkg-a returned error: %v", err)
	}
	if _, err := svc.Install(context.Background(), m2, "node-2"); err != nil {
		t.Fatalf("Install pkg-b returned error: %v", err)
	}
	if _, err := svc.Install(context.Background(), m3, "node-1"); err != nil {
		t.Fatalf("Install pkg-c returned error: %v", err)
	}

	records, err := svc.ListRecords(context.Background())
	if err != nil {
		t.Fatalf("ListRecords returned error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 records, got %d", len(records))
	}

	// Verify we can filter in-memory (API layer does this)
	filtered := make([]contractsinstall.InstallRecord, 0, len(records))
	for _, rec := range records {
		if rec.TargetNodeID == "node-1" {
			filtered = append(filtered, rec)
		}
	}
	if len(filtered) != 2 {
		t.Fatalf("expected 2 records for node-1, got %d", len(filtered))
	}
}
