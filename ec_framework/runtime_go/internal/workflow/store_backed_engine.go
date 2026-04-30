package workflow

import (
	"context"
	"fmt"
	"time"

	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
	"ec-framework/ec_framework/runtime_go/internal/store"
)

type Engine struct {
	store store.StateStore
}

func NewEngine(s store.StateStore) *Engine {
	return &Engine{store: s}
}

func (e *Engine) CreateTemplate(ctx context.Context, tpl contractswf.WorkflowTemplate) error {
	now := time.Now()
	if tpl.CreatedAt.IsZero() {
		tpl.CreatedAt = now
	}
	if tpl.UpdatedAt.IsZero() {
		tpl.UpdatedAt = now
	}
	if len(tpl.Steps) == 0 {
		return fmt.Errorf("workflow template must have at least one step")
	}
	return e.store.SaveWorkflowTemplate(ctx, tpl)
}

func (e *Engine) GetTemplate(ctx context.Context, id string) (contractswf.WorkflowTemplate, error) {
	return e.store.GetWorkflowTemplate(ctx, id)
}

func (e *Engine) ListTemplates(ctx context.Context, status string) ([]contractswf.WorkflowTemplate, error) {
	return e.store.ListWorkflowTemplatesFiltered(ctx, status)
}

func (e *Engine) ActivateTemplate(ctx context.Context, id string) error {
	tpl, err := e.store.GetWorkflowTemplate(ctx, id)
	if err != nil {
		return err
	}
	if !tpl.Status.CanTransitionTo(contractswf.TemplateStatusActive) {
		return fmt.Errorf("cannot activate template in status %s", tpl.Status)
	}
	tpl.Status = contractswf.TemplateStatusActive
	tpl.UpdatedAt = time.Now()
	return e.store.SaveWorkflowTemplate(ctx, tpl)
}

func (e *Engine) DeprecateTemplate(ctx context.Context, id string) error {
	tpl, err := e.store.GetWorkflowTemplate(ctx, id)
	if err != nil {
		return err
	}
	if !tpl.Status.CanTransitionTo(contractswf.TemplateStatusDeprecated) {
		return fmt.Errorf("cannot deprecate template in status %s", tpl.Status)
	}
	tpl.Status = contractswf.TemplateStatusDeprecated
	tpl.UpdatedAt = time.Now()
	return e.store.SaveWorkflowTemplate(ctx, tpl)
}

func (e *Engine) Instantiate(ctx context.Context, templateID string, input map[string]any) (*contractswf.WorkflowInstance, error) {
	tpl, err := e.store.GetWorkflowTemplate(ctx, templateID)
	if err != nil {
		return nil, err
	}
	if tpl.Status != contractswf.TemplateStatusActive {
		return nil, fmt.Errorf("cannot instantiate template in status %s", tpl.Status)
	}
	inst := &contractswf.WorkflowInstance{
		ID:          fmt.Sprintf("wfi-%d", time.Now().UnixNano()),
		TemplateID:  templateID,
		TemplateVer: tpl.Version,
		Status:      contractswf.InstanceStatusRunning,
		CurrentStep: 0,
		Input:       input,
		CreatedAt:   time.Now(),
	}
	if err := e.store.SaveWorkflowInstance(ctx, *inst); err != nil {
		return nil, err
	}
	return inst, nil
}

func (e *Engine) GetInstance(ctx context.Context, id string) (contractswf.WorkflowInstance, error) {
	return e.store.GetWorkflowInstance(ctx, id)
}

func (e *Engine) ListInstances(ctx context.Context) ([]contractswf.WorkflowInstance, error) {
	return e.store.ListWorkflowInstances(ctx)
}
