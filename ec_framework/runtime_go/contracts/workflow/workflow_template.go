package workflow

import "time"

type TemplateStatus string

const (
	TemplateStatusDraft      TemplateStatus = "draft"
	TemplateStatusActive     TemplateStatus = "active"
	TemplateStatusDeprecated TemplateStatus = "deprecated"
)

func (s TemplateStatus) CanTransitionTo(next TemplateStatus) bool {
	switch s {
	case TemplateStatusDraft:
		return next == TemplateStatusActive
	case TemplateStatusActive:
		return next == TemplateStatusDeprecated
	default:
		return false
	}
}

type FallbackStrategy string

const (
	FallbackCapabilityMatch FallbackStrategy = "capability_match"
	FallbackManual          FallbackStrategy = "manual"
	FallbackFail            FallbackStrategy = "fail"
)

type WorkflowStep struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	CapabilityRequired string            `json:"capability_required"`
	PreferredAgent     *string           `json:"preferred_agent,omitempty"`
	FallbackStrategy   FallbackStrategy  `json:"fallback_strategy"`
	InputMapping       map[string]string `json:"input_mapping,omitempty"`
	OutputMapping      map[string]string `json:"output_mapping,omitempty"`
}

type ErrorHandling struct {
	OnStepFailure     string `json:"on_step_failure"`
	MaxRetries        int    `json:"max_retries"`
	OnWorkflowFailure string `json:"on_workflow_failure"`
}

type WorkflowTemplate struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Version       string         `json:"version"`
	Description   string         `json:"description,omitempty"`
	Steps         []WorkflowStep `json:"steps"`
	ErrorHandling ErrorHandling  `json:"error_handling,omitempty"`
	CreatedBy     string         `json:"created_by"`
	Status        TemplateStatus `json:"status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type InstanceStatus string

const (
	InstanceStatusRunning   InstanceStatus = "running"
	InstanceStatusCompleted InstanceStatus = "completed"
	InstanceStatusFailed    InstanceStatus = "failed"
	InstanceStatusCancelled InstanceStatus = "cancelled"
)

func (s InstanceStatus) CanTransitionTo(next InstanceStatus) bool {
	switch s {
	case InstanceStatusRunning:
		return next == InstanceStatusCompleted || next == InstanceStatusFailed || next == InstanceStatusCancelled
	default:
		return false
	}
}

type StepResult struct {
	StepID    string         `json:"step_id"`
	AgentID   string         `json:"agent_id"`
	TaskID    string         `json:"task_id"`
	Status    string         `json:"status"`
	Output    map[string]any `json:"output,omitempty"`
	StartedAt time.Time      `json:"started_at"`
	EndedAt   *time.Time     `json:"ended_at,omitempty"`
}

type WorkflowInstance struct {
	ID          string         `json:"id"`
	TemplateID  string         `json:"template_id"`
	TemplateVer string         `json:"template_version"`
	Status      InstanceStatus `json:"status"`
	CurrentStep int            `json:"current_step"`
	Input       map[string]any `json:"input,omitempty"`
	StepResults []StepResult   `json:"step_results,omitempty"`
	TaskID      string         `json:"task_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
}
