package runtime

import "time"

type GovernanceEvent struct {
	EventID      string         `json:"event_id"`
	EventType    string         `json:"event_type"`
	TraceID      string         `json:"trace_id,omitempty"`
	TaskID       string         `json:"task_id,omitempty"`
	NodeID       string         `json:"node_id,omitempty"`
	InstallID    string         `json:"install_id,omitempty"`
	ProposalRef  string         `json:"proposal_ref,omitempty"`
	ApprovalRef  string         `json:"approval_ref,omitempty"`
	EventTime    time.Time      `json:"event_time"`
	Payload      map[string]any `json:"payload"`
	Actor        string         `json:"actor,omitempty"`
}
