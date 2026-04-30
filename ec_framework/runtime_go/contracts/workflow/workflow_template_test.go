package workflow_test

import (
	"testing"

	"ec-framework/ec_framework/runtime_go/contracts/workflow"
)

func TestWorkflowStepFallbackStrategies(t *testing.T) {
	if workflow.FallbackCapabilityMatch != "capability_match" {
		t.Error("unexpected fallback constant")
	}
	if workflow.FallbackManual != "manual" {
		t.Error("unexpected fallback constant")
	}
	if workflow.FallbackFail != "fail" {
		t.Error("unexpected fallback constant")
	}
}

func TestWorkflowTemplateStatusTransitions(t *testing.T) {
	if !workflow.TemplateStatusDraft.CanTransitionTo(workflow.TemplateStatusActive) {
		t.Error("draft should transition to active")
	}
	if workflow.TemplateStatusDraft.CanTransitionTo(workflow.TemplateStatusDeprecated) {
		t.Error("draft should NOT transition directly to deprecated")
	}
	if !workflow.TemplateStatusActive.CanTransitionTo(workflow.TemplateStatusDeprecated) {
		t.Error("active should transition to deprecated")
	}
	if workflow.TemplateStatusDeprecated.CanTransitionTo(workflow.TemplateStatusActive) {
		t.Error("deprecated should NOT transition to active")
	}
}

func TestInstanceStatusConstants(t *testing.T) {
	if workflow.InstanceStatusRunning != "running" {
		t.Error("unexpected instance status")
	}
	if workflow.InstanceStatusCompleted != "completed" {
		t.Error("unexpected instance status")
	}
}

func TestInstanceStatusTransitions(t *testing.T) {
	if !workflow.InstanceStatusRunning.CanTransitionTo(workflow.InstanceStatusCompleted) {
		t.Error("running should transition to completed")
	}
	if !workflow.InstanceStatusRunning.CanTransitionTo(workflow.InstanceStatusFailed) {
		t.Error("running should transition to failed")
	}
	if !workflow.InstanceStatusRunning.CanTransitionTo(workflow.InstanceStatusCancelled) {
		t.Error("running should transition to cancelled")
	}
	if workflow.InstanceStatusCompleted.CanTransitionTo(workflow.InstanceStatusRunning) {
		t.Error("completed should NOT transition to running")
	}
	if workflow.InstanceStatusFailed.CanTransitionTo(workflow.InstanceStatusRunning) {
		t.Error("failed should NOT transition to running")
	}
}
