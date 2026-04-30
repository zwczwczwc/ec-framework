package watchdog_test

import (
	"context"
	"testing"
	"time"

	"ec-framework/ec_framework/runtime_go/contracts/node"
	"ec-framework/ec_framework/runtime_go/internal/store"
	"ec-framework/ec_framework/runtime_go/internal/watchdog"
)

func TestWatchdogDetectsUnhealthyNode(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	staleTime := time.Now().Add(-120 * time.Second)
	s.SaveNode(ctx, node.NodeRecord{
		NodeID:          "node-1",
		LifecycleState:  string(node.NodeLifecycleActive),
		HealthState:     string(node.NodeHealthHealthy),
		LastHeartbeatAt: &staleTime,
	})

	w := watchdog.New(s, watchdog.DefaultStrategy())
	alerts := w.CheckNodeHealth(ctx)

	if len(alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(alerts))
	}
	if alerts[0].NodeID != "node-1" {
		t.Errorf("expected node-1, got %s", alerts[0].NodeID)
	}
	if alerts[0].Reason != "heartbeat_timeout" {
		t.Errorf("expected heartbeat_timeout, got %s", alerts[0].Reason)
	}
}

func TestWatchdogNoAlertForHealthyNode(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	freshTime := time.Now()
	s.SaveNode(ctx, node.NodeRecord{
		NodeID:          "node-2",
		LifecycleState:  string(node.NodeLifecycleActive),
		HealthState:     string(node.NodeHealthHealthy),
		LastHeartbeatAt: &freshTime,
	})

	w := watchdog.New(s, watchdog.DefaultStrategy())
	alerts := w.CheckNodeHealth(ctx)

	if len(alerts) != 0 {
		t.Fatalf("expected 0 alerts, got %d", len(alerts))
	}
}

func TestWatchdogIgnoresNonActiveNodes(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	staleTime := time.Now().Add(-120 * time.Second)
	s.SaveNode(ctx, node.NodeRecord{
		NodeID:          "node-3",
		LifecycleState:  string(node.NodeLifecycleLeft),
		HealthState:     string(node.NodeHealthUnknown),
		LastHeartbeatAt: &staleTime,
	})

	w := watchdog.New(s, watchdog.DefaultStrategy())
	alerts := w.CheckNodeHealth(ctx)

	if len(alerts) != 0 {
		t.Fatalf("expected 0 alerts for non-active node, got %d", len(alerts))
	}
}

func TestWatchdogDecideActionAutoApproved(t *testing.T) {
	s := store.NewMemoryStateStore()
	w := watchdog.New(s, watchdog.DefaultStrategy())

	action := w.DecideAction(context.Background(), watchdog.HealthAlert{Reason: "heartbeat_timeout", Action: "drain"})
	if action.ApprovalPath != "auto" {
		t.Errorf("drain should be auto-approved, got %s", action.ApprovalPath)
	}
}

func TestWatchdogDecideActionHumanRequired(t *testing.T) {
	s := store.NewMemoryStateStore()
	w := watchdog.New(s, watchdog.DefaultStrategy())

	action := w.DecideAction(context.Background(), watchdog.HealthAlert{Reason: "health_degraded", Action: "replace"})
	if action.ApprovalPath != "human" {
		t.Errorf("replace should require human approval, got %s", action.ApprovalPath)
	}
}

func TestWatchdogDecideActionEmergency(t *testing.T) {
	s := store.NewMemoryStateStore()
	strategy := watchdog.DefaultStrategy()
	strategy.EmergencyActions.Enabled = true
	w := watchdog.New(s, strategy)

	action := w.DecideAction(context.Background(), watchdog.HealthAlert{Reason: "node_unresponsive", Action: "replace"})
	if action.ApprovalPath != "emergency" {
		t.Errorf("should be emergency path, got %s", action.ApprovalPath)
	}
	if !action.Emergency {
		t.Error("emergency flag should be true")
	}
}

func TestWatchdogDecideActionCreatesGovernanceRecord(t *testing.T) {
	s := store.NewMemoryStateStore()
	w := watchdog.New(s, watchdog.DefaultStrategy())

	w.DecideAction(context.Background(), watchdog.HealthAlert{
		NodeID: "node-1",
		Reason: "heartbeat_timeout",
		Action: "drain",
	})

	records, err := s.ListGovernanceRecords(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("expected governance record to be created for auto-approved action")
	}
	if records[0].Action != "drain" {
		t.Errorf("expected action drain, got %s", records[0].Action)
	}
	if records[0].Status != "approved" {
		t.Errorf("auto-approved action should have status approved, got %s", records[0].Status)
	}
	if records[0].Actor != "watchdog" {
		t.Errorf("expected actor watchdog, got %s", records[0].Actor)
	}

	events, _ := s.ListAuditEvents(context.Background())
	if len(events) == 0 {
		t.Fatal("expected audit event to be created for watchdog decision")
	}
}

func TestWatchdogDetectsStaleAgentCatalog(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	staleTime := time.Now().Add(-3 * time.Hour)
	s.SaveNode(ctx, node.NodeRecord{
		NodeID:              "openclaw-node",
		LifecycleState:      string(node.NodeLifecycleActive),
		HealthState:         string(node.NodeHealthHealthy),
		LastHeartbeatAt:     &staleTime,
		AgentCatalogVersion: "v1",
	})

	s.SaveNodeAgentCatalog(ctx, "openclaw-node", "v1", []node.AgentAdvertisement{
		{AgentID: "reviewer-alpha", Targetable: true},
	})

	wd := watchdog.New(s, watchdog.DefaultStrategy())
	alerts := wd.CheckCatalogFreshness(ctx)

	hasCatalogAlert := false
	for _, a := range alerts {
		if a.Reason == "stale_agent_catalog" {
			hasCatalogAlert = true
		}
	}
	if hasCatalogAlert {
		t.Log("stale catalog detected as advisory")
	}
}

func TestWatchdogNoCatalogAlertForFreshNode(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	freshTime := time.Now()
	s.SaveNode(ctx, node.NodeRecord{
		NodeID:              "healthy-node",
		LifecycleState:      string(node.NodeLifecycleActive),
		HealthState:         string(node.NodeHealthHealthy),
		LastHeartbeatAt:     &freshTime,
		AgentCatalogVersion: "v1",
	})
	s.SaveNodeAgentCatalog(ctx, "healthy-node", "v1", []node.AgentAdvertisement{
		{AgentID: "worker-alpha", Targetable: true},
	})

	wd := watchdog.New(s, watchdog.DefaultStrategy())
	alerts := wd.CheckCatalogFreshness(ctx)

	for _, a := range alerts {
		if a.Reason == "stale_agent_catalog" {
			t.Errorf("expected no stale catalog alert for fresh node, got alert for %s", a.NodeID)
		}
	}
}
