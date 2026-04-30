package governance

import "time"

type GovernanceAction string

const (
	ActionInstall     GovernanceAction = "install"
	ActionRollback    GovernanceAction = "rollback"
	ActionNodeIsolate GovernanceAction = "node_isolate"
	ActionNodeReplace GovernanceAction = "node_replace"
	ActionForceLeave  GovernanceAction = "force_leave"
)

type GovernanceRecord struct {
	RecordID   string           `json:"record_id"`
	Action     GovernanceAction `json:"action"`
	TargetType string           `json:"target_type"` // "node" or "install"
	TargetID   string           `json:"target_id"`
	Actor      string           `json:"actor"`
	Status     string           `json:"status"` // "proposed", "approved", "executed", "failed", "rejected"
	Reason     string           `json:"reason"`
	ProposedAt time.Time        `json:"proposed_at"`
	ApprovedAt *time.Time       `json:"approved_at,omitempty"`
	ApprovedBy string           `json:"approved_by,omitempty"`
	ExecutedAt *time.Time       `json:"executed_at,omitempty"`
	Result     string           `json:"result,omitempty"`
}
