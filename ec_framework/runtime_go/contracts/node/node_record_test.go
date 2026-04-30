package node

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCapabilityProfileJSONRoundTrip(t *testing.T) {
	profile := CapabilityProfile{
		CapabilityID:          "cap-1",
		CapabilityKind:        "llm-inference",
		InputContractSummary:  "accepts text prompt",
		OutputContractSummary: "returns text completion",
		Constraints:           map[string]string{"max_tokens": "4096", "model": "gpt-4"},
		ProtocolSupport:       []string{"http", "grpc"},
	}

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("failed to marshal CapabilityProfile: %v", err)
	}

	var decoded CapabilityProfile
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal CapabilityProfile: %v", err)
	}

	if decoded.CapabilityID != profile.CapabilityID {
		t.Errorf("CapabilityID = %q, want %q", decoded.CapabilityID, profile.CapabilityID)
	}
	if decoded.CapabilityKind != profile.CapabilityKind {
		t.Errorf("CapabilityKind = %q, want %q", decoded.CapabilityKind, profile.CapabilityKind)
	}
	if decoded.InputContractSummary != profile.InputContractSummary {
		t.Errorf("InputContractSummary = %q, want %q", decoded.InputContractSummary, profile.InputContractSummary)
	}
	if decoded.OutputContractSummary != profile.OutputContractSummary {
		t.Errorf("OutputContractSummary = %q, want %q", decoded.OutputContractSummary, profile.OutputContractSummary)
	}
	if decoded.Constraints["max_tokens"] != "4096" {
		t.Errorf("Constraints[max_tokens] = %q, want %q", decoded.Constraints["max_tokens"], "4096")
	}
	if len(decoded.ProtocolSupport) != 2 {
		t.Fatalf("ProtocolSupport length = %d, want 2", len(decoded.ProtocolSupport))
	}
	if decoded.ProtocolSupport[0] != "http" || decoded.ProtocolSupport[1] != "grpc" {
		t.Errorf("ProtocolSupport = %v, want [http grpc]", decoded.ProtocolSupport)
	}
}

func TestCapabilityProfileOptionalFieldsOmitted(t *testing.T) {
	profile := CapabilityProfile{
		CapabilityID:          "cap-2",
		CapabilityKind:        "tool-execution",
		InputContractSummary:  "accepts tool call",
		OutputContractSummary: "returns tool result",
	}

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal into raw map: %v", err)
	}

	if _, exists := raw["constraints"]; exists {
		t.Error("constraints should be omitted when nil")
	}
	if _, exists := raw["protocol_support"]; exists {
		t.Error("protocol_support should be omitted when nil")
	}
}

func TestCapabilityProfileEmptyValues(t *testing.T) {
	profile := CapabilityProfile{}

	if profile.CapabilityID != "" {
		t.Errorf("expected empty CapabilityID, got %q", profile.CapabilityID)
	}
	if profile.CapabilityKind != "" {
		t.Errorf("expected empty CapabilityKind, got %q", profile.CapabilityKind)
	}
	if profile.InputContractSummary != "" {
		t.Errorf("expected empty InputContractSummary, got %q", profile.InputContractSummary)
	}
	if profile.OutputContractSummary != "" {
		t.Errorf("expected empty OutputContractSummary, got %q", profile.OutputContractSummary)
	}
	if profile.Constraints != nil {
		t.Errorf("expected nil Constraints, got %v", profile.Constraints)
	}
	if profile.ProtocolSupport != nil {
		t.Errorf("expected nil ProtocolSupport, got %v", profile.ProtocolSupport)
	}
}

func TestNodeRecordJSONRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	record := NodeRecord{
		NodeID:      "node-1",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Test Agent",
		CapabilityProfile: CapabilityProfile{
			CapabilityID:   "cap-1",
			CapabilityKind: "llm-inference",
		},
		LifecycleState:  string(NodeLifecycleActive),
		HealthState:     string(NodeHealthHealthy),
		LastHeartbeatAt: &now,
		LastSeenAt:      &now,
	}

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("failed to marshal NodeRecord: %v", err)
	}

	var decoded NodeRecord
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal NodeRecord: %v", err)
	}

	if decoded.NodeID != record.NodeID {
		t.Errorf("NodeID = %q, want %q", decoded.NodeID, record.NodeID)
	}
	if decoded.CompanyID != record.CompanyID {
		t.Errorf("CompanyID = %q, want %q", decoded.CompanyID, record.CompanyID)
	}
	if decoded.NodeKind != record.NodeKind {
		t.Errorf("NodeKind = %q, want %q", decoded.NodeKind, record.NodeKind)
	}
	if decoded.AdapterType != record.AdapterType {
		t.Errorf("AdapterType = %q, want %q", decoded.AdapterType, record.AdapterType)
	}
	if decoded.DisplayName != record.DisplayName {
		t.Errorf("DisplayName = %q, want %q", decoded.DisplayName, record.DisplayName)
	}
	if decoded.CapabilityProfile.CapabilityID != "cap-1" {
		t.Errorf("CapabilityProfile.CapabilityID = %q, want %q", decoded.CapabilityProfile.CapabilityID, "cap-1")
	}
	if decoded.LifecycleState != string(NodeLifecycleActive) {
		t.Errorf("LifecycleState = %q, want %q", decoded.LifecycleState, NodeLifecycleActive)
	}
	if decoded.HealthState != string(NodeHealthHealthy) {
		t.Errorf("HealthState = %q, want %q", decoded.HealthState, NodeHealthHealthy)
	}
	if decoded.LastHeartbeatAt == nil || !decoded.LastHeartbeatAt.Equal(now) {
		t.Errorf("LastHeartbeatAt mismatch")
	}
	if decoded.LastSeenAt == nil || !decoded.LastSeenAt.Equal(now) {
		t.Errorf("LastSeenAt mismatch")
	}
}

func TestNodeRecordOptionalTimeFieldsOmitted(t *testing.T) {
	record := NodeRecord{
		NodeID:      "node-2",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Agent Without Heartbeat",
		CapabilityProfile: CapabilityProfile{
			CapabilityID:   "cap-2",
			CapabilityKind: "tool-execution",
		},
		LifecycleState: string(NodeLifecycleRegistered),
		HealthState:    string(NodeHealthUnknown),
	}

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal into raw map: %v", err)
	}

	if _, exists := raw["last_heartbeat_at"]; exists {
		t.Error("last_heartbeat_at should be omitted when nil")
	}
	if _, exists := raw["last_seen_at"]; exists {
		t.Error("last_seen_at should be omitted when nil")
	}
}

func TestNodeRecordEmptyValues(t *testing.T) {
	record := NodeRecord{}

	if record.NodeID != "" {
		t.Errorf("expected empty NodeID, got %q", record.NodeID)
	}
	if record.CompanyID != "" {
		t.Errorf("expected empty CompanyID, got %q", record.CompanyID)
	}
	if record.NodeKind != "" {
		t.Errorf("expected empty NodeKind, got %q", record.NodeKind)
	}
	if record.AdapterType != "" {
		t.Errorf("expected empty AdapterType, got %q", record.AdapterType)
	}
	if record.DisplayName != "" {
		t.Errorf("expected empty DisplayName, got %q", record.DisplayName)
	}
	if record.LifecycleState != "" {
		t.Errorf("expected empty LifecycleState, got %q", record.LifecycleState)
	}
	if record.HealthState != "" {
		t.Errorf("expected empty HealthState, got %q", record.HealthState)
	}
	if record.LastHeartbeatAt != nil {
		t.Error("expected nil LastHeartbeatAt")
	}
	if record.LastSeenAt != nil {
		t.Error("expected nil LastSeenAt")
	}
}
