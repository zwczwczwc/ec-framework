package admission_test

import (
	"context"
	"testing"

	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	"ec-framework/ec_framework/runtime_go/internal/admission"
	"ec-framework/ec_framework/runtime_go/internal/store"
)

func TestSubmitCreatesPendingReport(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	svc := admission.NewService(s)

	report := contractsadmission.AdmissionReport{
		ID:        "adm-1",
		AgentName: "test-agent",
		Source:    "github.com/test/agent",
	}

	err := svc.Submit(ctx, report)
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	got, err := s.GetAdmissionReport(ctx, "adm-1")
	if err != nil {
		t.Fatalf("GetAdmissionReport failed: %v", err)
	}
	if got.Status != contractsadmission.StatusPending {
		t.Errorf("expected pending, got %s", got.Status)
	}
}

func TestApproveTransitionsToApproved(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	svc := admission.NewService(s)
	svc.Submit(ctx, contractsadmission.AdmissionReport{ID: "adm-2", AgentName: "test", Source: "github.com/test"})

	reviewer := "admin"
	err := svc.Approve(ctx, "adm-2", reviewer)
	if err != nil {
		t.Fatalf("Approve failed: %v", err)
	}

	got, _ := s.GetAdmissionReport(ctx, "adm-2")
	if got.Status != contractsadmission.StatusApproved {
		t.Errorf("expected approved, got %s", got.Status)
	}
	if got.ReviewedBy == nil || *got.ReviewedBy != reviewer {
		t.Errorf("expected reviewer %s, got %v", reviewer, got.ReviewedBy)
	}
}

func TestRejectTransitionsToRejected(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	svc := admission.NewService(s)
	svc.Submit(ctx, contractsadmission.AdmissionReport{ID: "adm-3", AgentName: "test", Source: "github.com/test"})

	reviewer := "admin"
	err := svc.Reject(ctx, "adm-3", reviewer)
	if err != nil {
		t.Fatalf("Reject failed: %v", err)
	}

	got, _ := s.GetAdmissionReport(ctx, "adm-3")
	if got.Status != contractsadmission.StatusRejected {
		t.Errorf("expected rejected, got %s", got.Status)
	}
}

func TestCannotApproveAlreadyRejected(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	svc := admission.NewService(s)

	report := contractsadmission.AdmissionReport{ID: "adm-4", AgentName: "test", Source: "github.com/test"}
	svc.Submit(ctx, report)
	svc.Reject(ctx, "adm-4", "admin")

	err := svc.Approve(ctx, "adm-4", "admin2")
	if err == nil {
		t.Error("expected error approving already rejected report")
	}
}

func TestCannotRejectAlreadyApproved(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	svc := admission.NewService(s)

	svc.Submit(ctx, contractsadmission.AdmissionReport{ID: "adm-5", AgentName: "test", Source: "github.com/test"})
	svc.Approve(ctx, "adm-5", "admin")

	err := svc.Reject(ctx, "adm-5", "admin2")
	if err == nil {
		t.Error("expected error rejecting already approved report")
	}
}
