// Deprecated: The embedded Watchdog is being externalized in Phase 5.
// This package will be removed once the external Watchdog service is verified.
// See docs/superpowers/specs/2026-04-29-phase5-universal-orchestration-design.md section 5.
package watchdog

import (
	"context"
	"fmt"
	"time"

	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	"ec-framework/ec_framework/runtime_go/contracts/node"
	"ec-framework/ec_framework/runtime_go/internal/store"
)

type HealthAlert struct {
	NodeID string `json:"node_id"`
	Reason string `json:"reason"`
	Action string `json:"action"`
}

type DecidedAction struct {
	Alert        HealthAlert `json:"alert"`
	ApprovalPath string      `json:"approval_path"` // "auto" | "human" | "emergency"
	Emergency    bool        `json:"emergency"`
}

type Watchdog struct {
	store    store.StateStore
	strategy *Strategy
}

func New(s store.StateStore, strategy *Strategy) *Watchdog {
	return &Watchdog{store: s, strategy: strategy}
}

func (w *Watchdog) CheckNodeHealth(ctx context.Context) []HealthAlert {
	var alerts []HealthAlert
	nodes, err := w.store.ListNodes(ctx)
	if err != nil {
		return alerts
	}

	timeout := w.strategy.HeartbeatTimeoutDuration()
	now := time.Now()

	for _, n := range nodes {
		if n.LifecycleState != string(node.NodeLifecycleActive) {
			continue
		}
		if n.LastHeartbeatAt == nil {
			alerts = append(alerts, HealthAlert{
				NodeID: n.NodeID,
				Reason: "heartbeat_timeout",
				Action: "drain",
			})
			continue
		}
		if now.Sub(*n.LastHeartbeatAt) > timeout {
			alerts = append(alerts, HealthAlert{
				NodeID: n.NodeID,
				Reason: "heartbeat_timeout",
				Action: "drain",
			})
		}
	}
	return alerts
}

func (w *Watchdog) DecideAction(ctx context.Context, alert HealthAlert) DecidedAction {
	if w.strategy.ShouldAutoApprove(alert.Action) {
		w.recordGovernanceDecision(ctx, alert, "auto", "approved")
		return DecidedAction{Alert: alert, ApprovalPath: "auto"}
	}
	if w.strategy.EmergencyActions.Enabled && alert.Reason == "node_unresponsive" {
		w.recordGovernanceDecision(ctx, alert, "emergency", "approved")
		return DecidedAction{Alert: alert, ApprovalPath: "emergency", Emergency: true}
	}
	w.recordGovernanceDecision(ctx, alert, "human", "proposed")
	return DecidedAction{Alert: alert, ApprovalPath: "human"}
}

func (w *Watchdog) CheckCatalogFreshness(ctx context.Context) []HealthAlert {
	var alerts []HealthAlert
	nodes, err := w.store.ListNodes(ctx)
	if err != nil {
		return alerts
	}

	staleDuration := w.strategy.CatalogStaleDuration()
	now := time.Now()

	for _, n := range nodes {
		if n.LifecycleState != string(node.NodeLifecycleActive) {
			continue
		}
		if n.AdvertisedAt != nil && now.Sub(*n.AdvertisedAt) > staleDuration {
			alerts = append(alerts, HealthAlert{
				NodeID: n.NodeID,
				Reason: "stale_agent_catalog",
				Action: "refresh_catalog",
			})
		}
	}
	return alerts
}

func (w *Watchdog) recordGovernanceDecision(ctx context.Context, alert HealthAlert, path string, status string) {
	now := time.Now().UTC()
	record := contractsgovernance.GovernanceRecord{
		RecordID:   fmt.Sprintf("gov-wd-%d", now.UnixNano()),
		Action:     contractsgovernance.GovernanceAction(alert.Action),
		TargetType: "node",
		TargetID:   alert.NodeID,
		Actor:      "watchdog",
		Status:     status,
		Reason:     fmt.Sprintf("watchdog detected: %s", alert.Reason),
		ProposedAt: now,
	}
	if status == "approved" {
		record.ApprovedAt = &now
		record.ApprovedBy = "watchdog_auto"
	}
	_ = w.store.SaveGovernanceRecord(ctx, record)
	_ = w.store.SaveAuditEvent(ctx, contractsaudit.AuditEvent{
		EventID:    fmt.Sprintf("audit-wd-%d", now.UnixNano()),
		EventType:  fmt.Sprintf("watchdog_%s_%s", alert.Action, status),
		Actor:      "watchdog",
		TargetType: "node",
		TargetID:   alert.NodeID,
		Timestamp:  now,
		Payload:    map[string]any{"reason": alert.Reason, "approval_path": path},
	})
}
