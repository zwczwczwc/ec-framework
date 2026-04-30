package node

import "testing"

func TestNodeHealthStateValidTransitions(t *testing.T) {
	cases := []struct {
		from NodeHealthState
		to   NodeHealthState
		want bool
	}{
		// healthy -> all other states
		{NodeHealthHealthy, NodeHealthDegraded, true},
		{NodeHealthHealthy, NodeHealthUnavailable, true},
		{NodeHealthHealthy, NodeHealthIsolated, true},
		{NodeHealthHealthy, NodeHealthHealthy, false},

		// degraded -> all other states
		{NodeHealthDegraded, NodeHealthHealthy, true},
		{NodeHealthDegraded, NodeHealthUnavailable, true},
		{NodeHealthDegraded, NodeHealthIsolated, true},
		{NodeHealthDegraded, NodeHealthDegraded, false},

		// unavailable -> all other states
		{NodeHealthUnavailable, NodeHealthHealthy, true},
		{NodeHealthUnavailable, NodeHealthDegraded, true},
		{NodeHealthUnavailable, NodeHealthIsolated, true},
		{NodeHealthUnavailable, NodeHealthUnavailable, false},

		// isolated -> all other states
		{NodeHealthIsolated, NodeHealthHealthy, true},
		{NodeHealthIsolated, NodeHealthDegraded, true},
		{NodeHealthIsolated, NodeHealthUnavailable, true},
		{NodeHealthIsolated, NodeHealthIsolated, false},

		// unknown -> all other states
		{NodeHealthUnknown, NodeHealthHealthy, true},
		{NodeHealthUnknown, NodeHealthDegraded, true},
		{NodeHealthUnknown, NodeHealthUnavailable, true},
		{NodeHealthUnknown, NodeHealthIsolated, true},
		{NodeHealthUnknown, NodeHealthUnknown, false},
	}

	for _, tc := range cases {
		if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
			t.Errorf("transition %q -> %q = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestNodeHealthStateUnknownStateCannotTransition(t *testing.T) {
	unknown := NodeHealthState("unknown_state")
	if unknown.CanTransitionTo(NodeHealthHealthy) {
		t.Error("unknown health state should not transition to healthy")
	}
	if unknown.CanTransitionTo(NodeHealthDegraded) {
		t.Error("unknown health state should not transition to degraded")
	}
}

func TestNodeHealthStateString(t *testing.T) {
	cases := []struct {
		state NodeHealthState
		want  string
	}{
		{NodeHealthHealthy, "healthy"},
		{NodeHealthDegraded, "degraded"},
		{NodeHealthUnavailable, "unavailable"},
		{NodeHealthIsolated, "isolated"},
		{NodeHealthUnknown, "unknown"},
	}

	for _, tc := range cases {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("NodeHealthState(%q).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}
