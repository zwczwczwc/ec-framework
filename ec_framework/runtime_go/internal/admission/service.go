package admission

import (
	"context"
	"fmt"
	"time"

	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	"ec-framework/ec_framework/runtime_go/internal/store"
)

type Service struct {
	store store.StateStore
}

func NewService(s store.StateStore) *Service {
	return &Service{store: s}
}

func (s *Service) Submit(ctx context.Context, report contractsadmission.AdmissionReport) error {
	report.Status = contractsadmission.StatusPending
	report.CreatedAt = time.Now()
	return s.store.SaveAdmissionReport(ctx, report)
}

func (s *Service) Approve(ctx context.Context, id string, reviewer string) error {
	report, err := s.store.GetAdmissionReport(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get admission report: %w", err)
	}
	if !report.Status.CanTransitionTo(contractsadmission.StatusApproved) {
		return fmt.Errorf("cannot approve admission report in status %s", report.Status)
	}
	report.Status = contractsadmission.StatusApproved
	report.ReviewedBy = &reviewer
	return s.store.SaveAdmissionReport(ctx, report)
}

func (s *Service) Reject(ctx context.Context, id string, reviewer string) error {
	report, err := s.store.GetAdmissionReport(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get admission report: %w", err)
	}
	if !report.Status.CanTransitionTo(contractsadmission.StatusRejected) {
		return fmt.Errorf("cannot reject admission report in status %s", report.Status)
	}
	report.Status = contractsadmission.StatusRejected
	report.ReviewedBy = &reviewer
	return s.store.SaveAdmissionReport(ctx, report)
}

func (s *Service) ListReports(ctx context.Context) ([]contractsadmission.AdmissionReport, error) {
	return s.store.ListAdmissionReports(ctx)
}

func (s *Service) GetReport(ctx context.Context, id string) (contractsadmission.AdmissionReport, error) {
	return s.store.GetAdmissionReport(ctx, id)
}
