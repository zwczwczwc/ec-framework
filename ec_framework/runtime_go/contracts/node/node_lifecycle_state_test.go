package node

import "testing"

func TestNodeLifecycleStateValidTransitions(t *testing.T) {
	cases := []struct {
		from NodeLifecycleState
		to   NodeLifecycleState
		want bool
	}{
		{NodeLifecycleRegistered, NodeLifecycleJoining, true},
		{NodeLifecycleRegistered, NodeLifecycleRetired, true},
		{NodeLifecycleJoining, NodeLifecycleActive, true},
		{NodeLifecycleJoining, NodeLifecycleDraining, true},
		{NodeLifecycleJoining, NodeLifecycleRetired, true},
		{NodeLifecycleActive, NodeLifecycleDraining, true},
		{NodeLifecycleActive, NodeLifecycleReplaced, true},
		{NodeLifecycleActive, NodeLifecycleRetired, true},
		{NodeLifecycleDraining, NodeLifecycleLeaving, true},
		{NodeLifecycleDraining, NodeLifecycleReplaced, true},
		{NodeLifecycleDraining, NodeLifecycleRetired, true},
		{NodeLifecycleLeaving, NodeLifecycleLeft, true},
		{NodeLifecycleLeft, NodeLifecycleActive, false},
		{NodeLifecycleRetired, NodeLifecycleActive, false},
	}

	for _, tc := range cases {
		if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
			t.Fatalf("transition %q -> %q = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestNodeLifecycleStateInvalidTransitions(t *testing.T) {
	invalidCases := []struct {
		from NodeLifecycleState
		to   NodeLifecycleState
	}{
		// registered cannot go to active, draining, leaving, left, replaced
		{NodeLifecycleRegistered, NodeLifecycleActive},
		{NodeLifecycleRegistered, NodeLifecycleDraining},
		{NodeLifecycleRegistered, NodeLifecycleLeaving},
		{NodeLifecycleRegistered, NodeLifecycleLeft},
		{NodeLifecycleRegistered, NodeLifecycleReplaced},
		// joining cannot go to joining, leaving, left, replaced
		{NodeLifecycleJoining, NodeLifecycleJoining},
		{NodeLifecycleJoining, NodeLifecycleLeaving},
		{NodeLifecycleJoining, NodeLifecycleLeft},
		{NodeLifecycleJoining, NodeLifecycleReplaced},
		// active cannot go to registered, joining, active, leaving, left
		{NodeLifecycleActive, NodeLifecycleRegistered},
		{NodeLifecycleActive, NodeLifecycleJoining},
		{NodeLifecycleActive, NodeLifecycleActive},
		{NodeLifecycleActive, NodeLifecycleLeaving},
		{NodeLifecycleActive, NodeLifecycleLeft},
		// draining cannot go to registered, joining, active, draining
		{NodeLifecycleDraining, NodeLifecycleRegistered},
		{NodeLifecycleDraining, NodeLifecycleJoining},
		{NodeLifecycleDraining, NodeLifecycleActive},
		{NodeLifecycleDraining, NodeLifecycleDraining},
		// leaving can only go to left
		{NodeLifecycleLeaving, NodeLifecycleRegistered},
		{NodeLifecycleLeaving, NodeLifecycleJoining},
		{NodeLifecycleLeaving, NodeLifecycleActive},
		{NodeLifecycleLeaving, NodeLifecycleDraining},
		{NodeLifecycleLeaving, NodeLifecycleLeaving},
		{NodeLifecycleLeaving, NodeLifecycleReplaced},
		{NodeLifecycleLeaving, NodeLifecycleRetired},
	}

	for _, tc := range invalidCases {
		if got := tc.from.CanTransitionTo(tc.to); got {
			t.Errorf("expected invalid transition %q -> %q to return false, got true", tc.from, tc.to)
		}
	}
}

func TestNodeLifecycleStateTerminalStatesCannotTransition(t *testing.T) {
	terminals := []NodeLifecycleState{NodeLifecycleLeft, NodeLifecycleReplaced, NodeLifecycleRetired}
	allStates := []NodeLifecycleState{
		NodeLifecycleRegistered, NodeLifecycleJoining, NodeLifecycleActive,
		NodeLifecycleDraining, NodeLifecycleLeaving, NodeLifecycleLeft,
		NodeLifecycleReplaced, NodeLifecycleRetired,
	}

	for _, terminal := range terminals {
		for _, target := range allStates {
			if terminal.CanTransitionTo(target) {
				t.Errorf("terminal state %q should not transition to %q", terminal, target)
			}
		}
	}
}

func TestNodeLifecycleStateUnknownStateCannotTransition(t *testing.T) {
	unknown := NodeLifecycleState("unknown")
	if unknown.CanTransitionTo(NodeLifecycleActive) {
		t.Error("unknown state should not transition to active")
	}
	if unknown.CanTransitionTo(NodeLifecycleRegistered) {
		t.Error("unknown state should not transition to registered")
	}
}

func TestNodeLifecycleStateString(t *testing.T) {
	cases := []struct {
		state NodeLifecycleState
		want  string
	}{
		{NodeLifecycleRegistered, "registered"},
		{NodeLifecycleJoining, "joining"},
		{NodeLifecycleActive, "active"},
		{NodeLifecycleDraining, "draining"},
		{NodeLifecycleLeaving, "leaving"},
		{NodeLifecycleLeft, "left"},
		{NodeLifecycleReplaced, "replaced"},
		{NodeLifecycleRetired, "retired"},
	}

	for _, tc := range cases {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("NodeLifecycleState(%q).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestNodeLifecycleStateSelfTransitions(t *testing.T) {
	nonTerminal := []NodeLifecycleState{
		NodeLifecycleRegistered, NodeLifecycleJoining, NodeLifecycleActive,
		NodeLifecycleDraining, NodeLifecycleLeaving,
	}

	for _, s := range nonTerminal {
		if s.CanTransitionTo(s) {
			t.Errorf("state %q should not be able to transition to itself", s)
		}
	}
}
