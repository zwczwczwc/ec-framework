package adapters_test

import (
	"context"
	"testing"

	"ec-framework/ec_framework/runtime_go/internal/adapters"
)

func TestCuratorAdapterImplementsInterface(t *testing.T) {
	// Compile-time check that CuratorAdapter implements Adapter
	var _ adapters.Adapter = (*adapters.CuratorAdapter)(nil)
}

func TestCuratorAdapterDescribeNode(t *testing.T) {
	a := adapters.NewCuratorAdapter("http://localhost:9000", "test-token")
	view, err := a.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode failed: %v", err)
	}
	if view.ExternalNodeID != "curator" {
		t.Errorf("expected curator, got %s", view.ExternalNodeID)
	}
	if view.NodeKind != "meta-member" {
		t.Errorf("expected meta-member, got %s", view.NodeKind)
	}
	if len(view.CapabilityProfile.ProtocolSupport) == 0 {
		t.Error("expected non-empty protocol support in capability profile")
	}
	if len(view.Agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(view.Agents))
	}
	if view.Agents[0].AgentID != "curator-agent" {
		t.Errorf("expected curator-agent, got %s", view.Agents[0].AgentID)
	}
	if !view.Agents[0].Targetable {
		t.Error("expected Targetable=true")
	}
}

func TestCuratorAdapterProbeHealth(t *testing.T) {
	a := adapters.NewCuratorAdapter("http://localhost:9000", "test-token")
	result, err := a.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth failed: %v", err)
	}
	if result.HealthState != "healthy" {
		t.Errorf("expected healthy, got %s", result.HealthState)
	}
}

func TestCuratorAdapterGetDynamicState(t *testing.T) {
	a := adapters.NewCuratorAdapter("http://localhost:9000", "test-token")
	state, err := a.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState failed: %v", err)
	}
	if state.Availability != "active" {
		t.Errorf("expected active, got %s", state.Availability)
	}
}

func TestCuratorAdapterSubmitTask(t *testing.T) {
	a := adapters.NewCuratorAdapter("http://localhost:9000", "test-token")
	receipt, err := a.SubmitTask(context.Background(), nil)
	if err != nil {
		t.Fatalf("SubmitTask failed: %v", err)
	}
	if !receipt.Accepted {
		t.Error("expected task to be accepted")
	}
}

func TestCuratorAdapterSubscribeEventsReturnsError(t *testing.T) {
	a := adapters.NewCuratorAdapter("http://localhost:9000", "test-token")
	ch, err := a.SubscribeEvents(context.Background(), adapters.SubscriptionConfig{})
	if err == nil {
		t.Error("expected error from SubscribeEvents stub")
	}
	if ch != nil {
		t.Error("expected nil channel when subscription is not implemented")
	}
}
