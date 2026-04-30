package resolver

import (
	"testing"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

func TestRuleBasedResolverReturnsExecutionHintForExecutableRequests(t *testing.T) {
	rules := DefaultRoutingRules()
	hint := rules.Resolve(RouteInput{
		SourceNodeID: "hermes-node",
		TaskType:     "task",
		Hints:        map[string]any{"requires_execution": true},
	})
	if hint != "execution" {
		t.Fatalf("expected execution capability hint, got %q", hint)
	}
}

func TestRuleBasedResolverReturnsConversationHintForNonExecutableRequests(t *testing.T) {
	rules := DefaultRoutingRules()
	hint := rules.Resolve(RouteInput{
		SourceNodeID: "hermes-node",
		TaskType:     "task",
		Hints:        map[string]any{"requires_execution": false},
	})
	if hint != "conversation" {
		t.Fatalf("expected conversation capability hint, got %q", hint)
	}
}

func TestRuleBasedResolverReturnsConversationHintAsDefault(t *testing.T) {
	rules := DefaultRoutingRules()
	hint := rules.Resolve(RouteInput{
		SourceNodeID: "hermes-node",
		TaskType:     "task",
		Hints:        nil,
	})
	if hint != "conversation" {
		t.Fatalf("expected conversation capability hint as default, got %q", hint)
	}
}

func TestRuleBasedResolverUsesExplicitCapabilityHintWhenSet(t *testing.T) {
	rules := DefaultRoutingRules()
	hint := rules.Resolve(RouteInput{
		SourceNodeID:   "hermes-node",
		TaskType:       "task",
		CapabilityHint: "custom-capability",
	})
	if hint != "custom-capability" {
		t.Fatalf("expected explicit CapabilityHint to take precedence, got %q", hint)
	}
}

func TestRouteInputFromTaskContextExtractsExecutionHintFromPayload(t *testing.T) {
	input := RouteInputFromTaskContext(contractsruntime.TaskContext{
		InputPayload: map[string]any{
			"requires_execution": true,
		},
	}, "task")
	if input.Hints["requires_execution"] != true {
		t.Fatal("expected requires_execution hint to be extracted from payload")
	}
}

func TestRouteInputFromTaskContextExtractsExecutionHintFromConstraints(t *testing.T) {
	input := RouteInputFromTaskContext(contractsruntime.TaskContext{
		Constraints: map[string]string{
			"requires_execution": "true",
		},
	}, "task")
	if input.Hints["requires_execution"] != true {
		t.Fatal("expected requires_execution hint to be extracted from constraints")
	}
}
