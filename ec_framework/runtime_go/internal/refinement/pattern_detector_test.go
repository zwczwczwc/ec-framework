package refinement_test

import (
	"context"
	"fmt"
	"testing"

	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
	"ec-framework/ec_framework/runtime_go/internal/refinement"
	"ec-framework/ec_framework/runtime_go/internal/store"
)

func TestDetectRecurringPattern(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		taskID := fmt.Sprintf("task-%d", i)
		s.SaveTask(ctx, contractsruntime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
		s.SaveHandoff(ctx, contractshandoff.HandoffRecord{
			HandoffID:    fmt.Sprintf("ho-%d-a", i),
			ParentTaskID: taskID,
			SourceNodeID: "hermes",
			TargetNodeID: "openclaw",
			HandoffState: string(contractshandoff.HandoffStateCompleted),
		})
	}

	detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
	patterns, err := detector.Detect(ctx)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}
	if len(patterns) == 0 {
		t.Fatal("expected at least one pattern")
	}
	found := false
	for _, p := range patterns {
		if p.SourceNodeID == "hermes" && p.TargetNodeID == "openclaw" {
			found = true
			if p.OccurrenceCount < 10 {
				t.Errorf("expected >= 10 occurrences, got %d", p.OccurrenceCount)
			}
			if p.SuccessRate < 0.8 {
				t.Errorf("expected >= 0.8 success rate, got %f", p.SuccessRate)
			}
		}
	}
	if !found {
		t.Error("expected hermes->openclaw pattern not found")
	}
}

func TestNoPatternBelowThreshold(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	// Only 5 handoffs — below min threshold of 10
	for i := 0; i < 5; i++ {
		taskID := fmt.Sprintf("task-%d", i)
		s.SaveTask(ctx, contractsruntime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
		s.SaveHandoff(ctx, contractshandoff.HandoffRecord{
			HandoffID:    fmt.Sprintf("ho-%d", i),
			ParentTaskID: taskID,
			SourceNodeID: "hermes",
			TargetNodeID: "openclaw",
			HandoffState: string(contractshandoff.HandoffStateCompleted),
		})
	}

	detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
	patterns, err := detector.Detect(ctx)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}
	if len(patterns) != 0 {
		t.Errorf("expected 0 patterns below threshold, got %d", len(patterns))
	}
}

func TestNoPatternWithLowSuccessRate(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	// 10 handoffs but only 5 completed (50% success rate)
	for i := 0; i < 10; i++ {
		taskID := fmt.Sprintf("task-%d", i)
		s.SaveTask(ctx, contractsruntime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
		state := string(contractshandoff.HandoffStateCompleted)
		if i >= 5 {
			state = string(contractshandoff.HandoffStateFailed)
		}
		s.SaveHandoff(ctx, contractshandoff.HandoffRecord{
			HandoffID:    fmt.Sprintf("ho-%d", i),
			ParentTaskID: taskID,
			SourceNodeID: "hermes",
			TargetNodeID: "openclaw",
			HandoffState: state,
		})
	}

	detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
	patterns, err := detector.Detect(ctx)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}
	if len(patterns) != 0 {
		t.Errorf("expected 0 patterns with low success rate, got %d", len(patterns))
	}
}

func TestProposeWorkflowFromPatterns(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	for i := 0; i < 12; i++ {
		taskID := fmt.Sprintf("task-%d", i)
		s.SaveTask(ctx, contractsruntime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
		s.SaveHandoff(ctx, contractshandoff.HandoffRecord{
			HandoffID:    fmt.Sprintf("ho-%d", i),
			ParentTaskID: taskID,
			SourceNodeID: "hermes",
			TargetNodeID: "openclaw",
			HandoffState: string(contractshandoff.HandoffStateCompleted),
		})
	}

	detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
	templates, err := detector.ProposeWorkflows(ctx)
	if err != nil {
		t.Fatalf("ProposeWorkflows failed: %v", err)
	}
	if len(templates) == 0 {
		t.Fatal("expected at least one proposed workflow")
	}
	tpl := templates[0]
	if tpl.CreatedBy != "architect_refined" {
		t.Errorf("expected architect_refined, got %s", tpl.CreatedBy)
	}
	if tpl.Status != contractswf.TemplateStatusDraft {
		t.Errorf("proposed workflow should be in draft status, got %s", tpl.Status)
	}
	if len(tpl.Steps) < 2 {
		t.Errorf("expected at least 2 steps (hermes + openclaw), got %d", len(tpl.Steps))
	}
}

func TestProposeMultiStepWorkflow(t *testing.T) {
	s := store.NewMemoryStateStore()
	ctx := context.Background()

	// Create hermes->openclaw and openclaw->bridge patterns
	for i := 0; i < 11; i++ {
		taskID := fmt.Sprintf("task-a-%d", i)
		s.SaveTask(ctx, contractsruntime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
		s.SaveHandoff(ctx, contractshandoff.HandoffRecord{
			HandoffID:    fmt.Sprintf("ho-a-%d", i),
			ParentTaskID: taskID,
			SourceNodeID: "hermes",
			TargetNodeID: "openclaw",
			HandoffState: string(contractshandoff.HandoffStateCompleted),
		})
	}
	for i := 0; i < 11; i++ {
		taskID := fmt.Sprintf("task-b-%d", i)
		s.SaveTask(ctx, contractsruntime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
		s.SaveHandoff(ctx, contractshandoff.HandoffRecord{
			HandoffID:    fmt.Sprintf("ho-b-%d", i),
			ParentTaskID: taskID,
			SourceNodeID: "openclaw",
			TargetNodeID: "bridge",
			HandoffState: string(contractshandoff.HandoffStateCompleted),
		})
	}

	detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
	templates, err := detector.ProposeWorkflows(ctx)
	if err != nil {
		t.Fatalf("ProposeWorkflows failed: %v", err)
	}
	if len(templates) == 0 {
		t.Fatal("expected at least one proposed workflow")
	}

	// Find the multi-step proposal
	var found bool
	for _, tpl := range templates {
		if len(tpl.Steps) >= 3 {
			found = true
			if tpl.Steps[0].PreferredAgent != nil && *tpl.Steps[0].PreferredAgent != "hermes" {
				t.Errorf("first step should prefer hermes, got %s", *tpl.Steps[0].PreferredAgent)
			}
		}
	}
	if !found {
		t.Error("expected a multi-step workflow proposal (hermes->openclaw->bridge)")
	}
}
