package install

import "time"

type InstallRecord struct {
	InstallID        string         `json:"install_id"`
	PackageRef       string         `json:"package_ref"`
	TargetNodeID     string         `json:"target_node_id"`
	ExecutionState   string         `json:"execution_state"`
	ManifestChecksum string         `json:"manifest_checksum,omitempty"`
	InstallSteps     []InstallStep  `json:"install_steps,omitempty"`
	InstallResult    *InstallResult `json:"install_result,omitempty"`
	RollbackResult   *RollbackResult `json:"rollback_result,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	CompletedAt      *time.Time     `json:"completed_at,omitempty"`
}
