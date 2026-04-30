package workflow_test

import (
	"context"
	"testing"

	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
	"ec-framework/ec_framework/runtime_go/internal/store"
	"ec-framework/ec_framework/runtime_go/internal/workflow"
)

func TestCreateWorkflowTemplate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	agent := "hermes"
	tpl := contractswf.WorkflowTemplate{
		ID:      "wf-1",
		Name:    "code-review",
		Version: "1.0.0",
		Steps: []contractswf.WorkflowStep{
			{ID: "s1", Name: "generate", CapabilityRequired: "code_generation", PreferredAgent: &agent, FallbackStrategy: contractswf.FallbackCapabilityMatch},
		},
		CreatedBy: "human",
		Status:    contractswf.TemplateStatusDraft,
	}

	err := engine.CreateTemplate(ctx, tpl)
	if err != nil {
		t.Fatalf("CreateTemplate failed: %v", err)
	}

	got, err := engine.GetTemplate(ctx, "wf-1")
	if err != nil {
		t.Fatalf("GetTemplate failed: %v", err)
	}
	if got.Name != "code-review" {
		t.Errorf("expected code-review, got %s", got.Name)
	}
	if got.Status != contractswf.TemplateStatusDraft {
		t.Errorf("expected draft, got %s", got.Status)
	}
}

func TestActivateTemplate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-2", Name: "test", Version: "1.0.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusDraft}
	engine.CreateTemplate(ctx, tpl)

	err := engine.ActivateTemplate(ctx, "wf-2")
	if err != nil {
		t.Fatalf("ActivateTemplate failed: %v", err)
	}

	got, _ := engine.GetTemplate(ctx, "wf-2")
	if got.Status != contractswf.TemplateStatusActive {
		t.Errorf("expected active, got %s", got.Status)
	}
}

func TestCannotActivateDeprecatedTemplate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-3", Name: "test", Version: "1.0.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusDeprecated}
	engine.CreateTemplate(ctx, tpl)

	err := engine.ActivateTemplate(ctx, "wf-3")
	if err == nil {
		t.Error("expected error activating deprecated template")
	}
}

func TestInstantiateWorkflow(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-4", Name: "test", Version: "1.0.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusActive}
	engine.CreateTemplate(ctx, tpl)

	inst, err := engine.Instantiate(ctx, "wf-4", map[string]any{"input": "test"})
	if err != nil {
		t.Fatalf("Instantiate failed: %v", err)
	}
	if inst.TemplateID != "wf-4" {
		t.Errorf("expected template wf-4, got %s", inst.TemplateID)
	}
	if inst.Status != contractswf.InstanceStatusRunning {
		t.Errorf("expected running, got %s", inst.Status)
	}
}

func TestCannotInstantiateDraftTemplate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-5", Name: "test", Version: "1.0.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusDraft}
	engine.CreateTemplate(ctx, tpl)

	_, err := engine.Instantiate(ctx, "wf-5", nil)
	if err == nil {
		t.Error("expected error instantiating draft template")
	}
}

func TestDeprecateTemplate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-6", Name: "test", Version: "1.0.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusActive}
	engine.CreateTemplate(ctx, tpl)

	err := engine.DeprecateTemplate(ctx, "wf-6")
	if err != nil {
		t.Fatalf("DeprecateTemplate failed: %v", err)
	}

	got, _ := engine.GetTemplate(ctx, "wf-6")
	if got.Status != contractswf.TemplateStatusDeprecated {
		t.Errorf("expected deprecated, got %s", got.Status)
	}
}

func TestListTemplatesFiltered(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	engine.CreateTemplate(ctx, contractswf.WorkflowTemplate{ID: "wf-a", Name: "a", Version: "1.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusDraft})
	engine.CreateTemplate(ctx, contractswf.WorkflowTemplate{ID: "wf-b", Name: "b", Version: "1.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusActive})

	draftOnly, _ := engine.ListTemplates(ctx, "draft")
	if len(draftOnly) != 1 {
		t.Errorf("expected 1 draft, got %d", len(draftOnly))
	}

	all, _ := engine.ListTemplates(ctx, "")
	if len(all) != 2 {
		t.Errorf("expected 2 total, got %d", len(all))
	}
}

func TestCannotInstantiateDeprecatedTemplate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-dep", Name: "test", Version: "1.0.0", Steps: []contractswf.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: contractswf.TemplateStatusDeprecated}
	engine.CreateTemplate(ctx, tpl)

	_, err := engine.Instantiate(ctx, "wf-dep", nil)
	if err == nil {
		t.Error("expected error instantiating deprecated template")
	}
}

func TestCreateTemplateRequiresSteps(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()
	engine := workflow.NewEngine(s)

	tpl := contractswf.WorkflowTemplate{ID: "wf-nosteps", Name: "test", Version: "1.0.0", CreatedBy: "human", Status: contractswf.TemplateStatusDraft}
	err := engine.CreateTemplate(ctx, tpl)
	if err == nil {
		t.Error("expected error creating template with no steps")
	}
}
