package admission_test

import (
	"testing"

	"ec-framework/ec_framework/runtime_go/contracts/admission"
)

func TestAdmissionReportStatusTransitions(t *testing.T) {
	if !admission.StatusPending.CanTransitionTo(admission.StatusApproved) {
		t.Error("pending should transition to approved")
	}
	if !admission.StatusPending.CanTransitionTo(admission.StatusRejected) {
		t.Error("pending should transition to rejected")
	}
	if admission.StatusApproved.CanTransitionTo(admission.StatusRejected) {
		t.Error("approved should NOT transition to rejected")
	}
	if admission.StatusRejected.CanTransitionTo(admission.StatusApproved) {
		t.Error("rejected should NOT transition to approved")
	}
}

func TestAdmissionStatusConstants(t *testing.T) {
	if admission.StatusPending != "pending" {
		t.Error("unexpected pending status")
	}
	if admission.StatusApproved != "approved" {
		t.Error("unexpected approved status")
	}
	if admission.StatusRejected != "rejected" {
		t.Error("unexpected rejected status")
	}
}
