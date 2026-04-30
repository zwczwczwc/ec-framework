package install

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

var installSeq uint64

type Service struct {
	store    internalstore.StateStore
	executor *Executor
	rollback *RollbackExecutor
}

func NewService(store internalstore.StateStore) *Service {
	return &Service{
		store:    store,
		executor: NewExecutor(),
		rollback: NewRollbackExecutor(),
	}
}

func (s *Service) Install(ctx context.Context, manifest contractsinstall.PackageManifest, targetNodeID string) (contractsinstall.InstallRecord, error) {
	env := contractsinstall.TargetEnvironment{
		RuntimeVersion: "1.0.0",
	}
	report := ValidateCompatibility(manifest, env)
	if !report.Compatible {
		record := contractsinstall.InstallRecord{
			InstallID:        fmt.Sprintf("install-%d-%d", time.Now().UnixNano(), atomic.AddUint64(&installSeq, 1)),
			PackageRef:       fmt.Sprintf("%s@%s", manifest.Name, manifest.Version),
			TargetNodeID:     targetNodeID,
			ExecutionState:   "compatibility_failed",
			ManifestChecksum: manifest.Checksum,
			InstallSteps:     manifest.InstallSteps,
			InstallResult: &contractsinstall.InstallResult{
				Success: false,
				Message: fmt.Sprintf("compatibility check failed: %v", report.Errors),
			},
			CreatedAt: time.Now().UTC(),
		}
		if err := s.store.SaveInstallRecord(ctx, record); err != nil {
			return contractsinstall.InstallRecord{}, err
		}
		return record, nil
	}

	result, err := s.executor.Execute(manifest)
	if err != nil {
		return contractsinstall.InstallRecord{}, fmt.Errorf("execute install: %w", err)
	}

	state := "completed"
	if !result.Success {
		state = "failed"
	}

	now := time.Now().UTC()
	record := contractsinstall.InstallRecord{
		InstallID:        fmt.Sprintf("install-%d-%d", now.UnixNano(), atomic.AddUint64(&installSeq, 1)),
		PackageRef:       fmt.Sprintf("%s@%s", manifest.Name, manifest.Version),
		TargetNodeID:     targetNodeID,
		ExecutionState:   state,
		ManifestChecksum: manifest.Checksum,
		InstallSteps:     manifest.InstallSteps,
		InstallResult:    &result,
		CreatedAt:        now,
		CompletedAt:      &now,
	}

	if !result.Success {
		rollbackResult := s.rollback.Rollback(manifest, result)
		record.RollbackResult = &rollbackResult
		record.ExecutionState = "rolled_back"
	}

	if err := s.store.SaveInstallRecord(ctx, record); err != nil {
		return contractsinstall.InstallRecord{}, err
	}
	return record, nil
}

func (s *Service) GetRecord(ctx context.Context, installID string) (contractsinstall.InstallRecord, error) {
	return s.store.GetInstallRecord(ctx, installID)
}

func (s *Service) ListRecords(ctx context.Context) ([]contractsinstall.InstallRecord, error) {
	return s.store.ListInstallRecords(ctx)
}

func (s *Service) Rollback(ctx context.Context, installID string) (contractsinstall.InstallRecord, error) {
	record, err := s.store.GetInstallRecord(ctx, installID)
	if err != nil {
		return contractsinstall.InstallRecord{}, fmt.Errorf("get install record: %w", err)
	}

	if record.ExecutionState == "rolled_back" {
		return record, fmt.Errorf("install %s already rolled back", installID)
	}

	if record.InstallResult == nil {
		return record, fmt.Errorf("install %s has no install result to rollback", installID)
	}

	name := record.PackageRef
	version := ""
	if at := len(record.PackageRef) - 1; at >= 0 {
		for i := at; i >= 0; i-- {
			if record.PackageRef[i] == '@' {
				name = record.PackageRef[:i]
				version = record.PackageRef[i+1:]
				break
			}
		}
	}
	manifest := contractsinstall.PackageManifest{
		Name:     name,
		Version:  version,
		Checksum: record.ManifestChecksum,
		InstallSteps: record.InstallSteps,
	}

	rollbackResult := s.rollback.Rollback(manifest, *record.InstallResult)

	now := time.Now().UTC()
	record.RollbackResult = &rollbackResult
	record.CompletedAt = &now

	if rollbackResult.Success {
		record.ExecutionState = "rolled_back"
	} else {
		record.ExecutionState = "rollback_failed"
	}

	if err := s.store.SaveInstallRecord(ctx, record); err != nil {
		return contractsinstall.InstallRecord{}, fmt.Errorf("save rollback record: %w", err)
	}
	return record, nil
}
