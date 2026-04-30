package governance

import (
	"context"
	"fmt"
	"time"

	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

// AuditPersistHooks wraps another Hooks implementation and persists audit
// events to the StateStore after each pre-action and post-action call.
type AuditPersistHooks struct {
	inner  Hooks
	store  internalstore.StateStore
}

// NewAuditPersistHooks wraps inner with audit event persistence.
// If inner is nil, only persistence is performed (no delegation).
func NewAuditPersistHooks(inner Hooks, store internalstore.StateStore) *AuditPersistHooks {
	return &AuditPersistHooks{inner: inner, store: store}
}

func (h *AuditPersistHooks) PreAction(ctx context.Context, event contractsruntime.GovernanceEvent) error {
	if h.inner != nil {
		if err := h.inner.PreAction(ctx, event); err != nil {
			return err
		}
	}
	h.persistAuditEvent(ctx, event, "pre")
	return nil
}

func (h *AuditPersistHooks) PostAction(ctx context.Context, event contractsruntime.GovernanceEvent) error {
	if h.inner != nil {
		if err := h.inner.PostAction(ctx, event); err != nil {
			return err
		}
	}
	h.persistAuditEvent(ctx, event, "post")
	return nil
}

func (h *AuditPersistHooks) persistAuditEvent(ctx context.Context, event contractsruntime.GovernanceEvent, phase string) {
	targetType := "unknown"
	targetID := ""
	if event.NodeID != "" {
		targetType = "node"
		targetID = event.NodeID
	} else if event.InstallID != "" {
		targetType = "install"
		targetID = event.InstallID
	} else if event.TaskID != "" {
		targetType = "task"
		targetID = event.TaskID
	}

	auditEvent := contractsaudit.AuditEvent{
		EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
		EventType:  fmt.Sprintf("governance_%s_%s", phase, event.EventType),
		Actor:      event.Actor,
		TargetType: targetType,
		TargetID:   targetID,
		Timestamp:  event.EventTime,
		Payload:    event.Payload,
	}
	if err := h.store.SaveAuditEvent(ctx, auditEvent); err != nil {
		// Audit persistence failure should not block the governance action.
		// The inner hooks (LoggingHooks) already logged the event.
		_ = err
	}
}
