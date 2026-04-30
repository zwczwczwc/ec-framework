package watchdog_test

import (
	"testing"
	"time"

	"ec-framework/ec_framework/runtime_go/internal/watchdog"
)

func TestDefaultStrategy(t *testing.T) {
	s := watchdog.DefaultStrategy()
	if s.HealthCheckInterval != "30s" {
		t.Errorf("expected 30s, got %s", s.HealthCheckInterval)
	}
	if s.HeartbeatTimeout != "90s" {
		t.Errorf("expected 90s, got %s", s.HeartbeatTimeout)
	}
	if s.AutoApprove.Drain != true {
		t.Error("drain should be auto-approved by default")
	}
	if s.AutoApprove.Replace != false {
		t.Error("replace should NOT be auto-approved by default")
	}
	if s.EmergencyActions.Enabled != false {
		t.Error("emergency actions should be disabled by default")
	}
}

func TestStrategyShouldAutoApprove(t *testing.T) {
	s := watchdog.DefaultStrategy()
	if !s.ShouldAutoApprove("drain") {
		t.Error("drain should be auto-approved")
	}
	if !s.ShouldAutoApprove("isolate") {
		t.Error("isolate should be auto-approved")
	}
	if s.ShouldAutoApprove("replace") {
		t.Error("replace should NOT be auto-approved")
	}
	if s.ShouldAutoApprove("force_leave") {
		t.Error("force_leave should NOT be auto-approved")
	}
	if s.ShouldAutoApprove("unknown_action") {
		t.Error("unknown action should NOT be auto-approved")
	}
}

func TestStrategyDurations(t *testing.T) {
	s := watchdog.DefaultStrategy()
	if s.HealthCheckDuration() != 30*time.Second {
		t.Errorf("expected 30s duration, got %v", s.HealthCheckDuration())
	}
	if s.HeartbeatTimeoutDuration() != 90*time.Second {
		t.Errorf("expected 90s duration, got %v", s.HeartbeatTimeoutDuration())
	}
}
