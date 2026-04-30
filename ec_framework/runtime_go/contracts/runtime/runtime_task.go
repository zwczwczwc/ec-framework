package runtime

import "time"

type RuntimeTask struct {
	TaskID                   string            `json:"task_id"`
	TraceID                  string            `json:"trace_id"`
	CompanyID                string            `json:"company_id"`
	OriginRequestID          string            `json:"origin_request_id"`
	TaskType                 string            `json:"task_type"`
	TaskContext              TaskContext       `json:"task_context"`
	Constraints              map[string]string `json:"constraints,omitempty"`
	CurrentState             string            `json:"current_state"`
	OwnerNodeID              string            `json:"owner_node_id,omitempty"`
	MainAgentBinding         string            `json:"main_agent_binding,omitempty"`
	CoordinationOwnerNodeID  string            `json:"coordination_owner_node_id,omitempty"`
	CoordinationOwnerAgentID string            `json:"coordination_owner_agent_id,omitempty"`
	ExecutionOwnerNodeID     string            `json:"execution_owner_node_id,omitempty"`
	ExecutionOwnerAgentID    string            `json:"execution_owner_agent_id,omitempty"`
	CurrentHandoffID         string            `json:"current_handoff_id,omitempty"`
	MainAgentBindingReason   string            `json:"main_agent_binding_reason,omitempty"`
	CreatedAt                time.Time         `json:"created_at"`
	UpdatedAt                time.Time         `json:"updated_at"`
}
