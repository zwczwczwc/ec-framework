package node

import "time"

type AgentAdvertisement struct {
	AgentID         string   `json:"agent_id"`
	DisplayName     string   `json:"display_name"`
	DepartmentScope []string `json:"department_scope,omitempty"`
	Capabilities    []string `json:"capabilities,omitempty"`
	Targetable      bool     `json:"targetable"`
}

type NodeRecord struct {
	NodeID              string               `json:"node_id"`
	CompanyID           string               `json:"company_id"`
	NodeKind            string               `json:"node_kind"`
	AdapterType         string               `json:"adapter_type"`
	DisplayName         string               `json:"display_name"`
	CapabilityProfile   CapabilityProfile    `json:"capability_profile"`
	DepartmentScope     []string             `json:"department_scope,omitempty"`
	LifecycleState      string               `json:"lifecycle_state"`
	HealthState         string               `json:"health_state"`
	LastHeartbeatAt     *time.Time           `json:"last_heartbeat_at,omitempty"`
	LastSeenAt          *time.Time           `json:"last_seen_at,omitempty"`
	AgentCatalogVersion string               `json:"agent_catalog_version,omitempty"`
	AdvertisedAt        *time.Time           `json:"advertised_at,omitempty"`
}
