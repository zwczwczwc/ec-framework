package handoff

import "testing"

func TestHandoffStateValidTransitions(t *testing.T) {
	cases := []struct {
		from HandoffState
		to   HandoffState
		want bool
	}{
		{HandoffStateCreated, HandoffStateSubmitted, true},
		{HandoffStateCreated, HandoffStateFailed, true},
		{HandoffStateSubmitted, HandoffStateAccepted, true},
		{HandoffStateSubmitted, HandoffStateRejected, true},
		{HandoffStateSubmitted, HandoffStateFailed, true},
		{HandoffStateAccepted, HandoffStateInProgress, true},
		{HandoffStateAccepted, HandoffStateFailed, true},
		{HandoffStateInProgress, HandoffStateCompleted, true},
		{HandoffStateInProgress, HandoffStateFailed, true},
		{HandoffStateInProgress, HandoffStateCancelled, true},
		{HandoffStateCompleted, HandoffStateSubmitted, false},
	}

	for _, tc := range cases {
		if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
			t.Fatalf("transition %q -> %q = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestHandoffStateInvalidTransitions(t *testing.T) {
	invalidCases := []struct {
		from HandoffState
		to   HandoffState
	}{
		// created cannot go to accepted, in-progress, completed, rejected, cancelled
		{HandoffStateCreated, HandoffStateAccepted},
		{HandoffStateCreated, HandoffStateInProgress},
		{HandoffStateCreated, HandoffStateCompleted},
		{HandoffStateCreated, HandoffStateRejected},
		{HandoffStateCreated, HandoffStateCancelled},
		// submitted cannot go to submitted, in-progress, completed, cancelled
		{HandoffStateSubmitted, HandoffStateSubmitted},
		{HandoffStateSubmitted, HandoffStateInProgress},
		{HandoffStateSubmitted, HandoffStateCompleted},
		{HandoffStateSubmitted, HandoffStateCancelled},
		// accepted cannot go to created, submitted, accepted, completed, rejected, cancelled
		{HandoffStateAccepted, HandoffStateCreated},
		{HandoffStateAccepted, HandoffStateSubmitted},
		{HandoffStateAccepted, HandoffStateAccepted},
		{HandoffStateAccepted, HandoffStateCompleted},
		{HandoffStateAccepted, HandoffStateRejected},
		{HandoffStateAccepted, HandoffStateCancelled},
		// in-progress cannot go to created, submitted, accepted, in-progress
		{HandoffStateInProgress, HandoffStateCreated},
		{HandoffStateInProgress, HandoffStateSubmitted},
		{HandoffStateInProgress, HandoffStateAccepted},
		{HandoffStateInProgress, HandoffStateInProgress},
		// terminal states cannot transition to anything
		{HandoffStateCompleted, HandoffStateCreated},
		{HandoffStateCompleted, HandoffStateAccepted},
		{HandoffStateCompleted, HandoffStateFailed},
		{HandoffStateRejected, HandoffStateCreated},
		{HandoffStateRejected, HandoffStateSubmitted},
		{HandoffStateCancelled, HandoffStateCreated},
		{HandoffStateCancelled, HandoffStateSubmitted},
		{HandoffStateFailed, HandoffStateCreated},
		{HandoffStateFailed, HandoffStateSubmitted},
	}

	for _, tc := range invalidCases {
		if got := tc.from.CanTransitionTo(tc.to); got {
			t.Errorf("expected invalid transition %q -> %q to return false, got true", tc.from, tc.to)
		}
	}
}

func TestHandoffStateTerminalStatesCannotTransition(t *testing.T) {
	terminals := []HandoffState{HandoffStateCompleted, HandoffStateRejected, HandoffStateCancelled, HandoffStateFailed}
	allStates := []HandoffState{
		HandoffStateCreated, HandoffStateSubmitted, HandoffStateAccepted,
		HandoffStateInProgress, HandoffStateCompleted, HandoffStateRejected,
		HandoffStateCancelled, HandoffStateFailed,
	}

	for _, terminal := range terminals {
		for _, target := range allStates {
			if terminal.CanTransitionTo(target) {
				t.Errorf("terminal state %q should not transition to %q", terminal, target)
			}
		}
	}
}

func TestHandoffStateUnknownStateCannotTransition(t *testing.T) {
	unknown := HandoffState("unknown")
	if unknown.CanTransitionTo(HandoffStateCreated) {
		t.Error("unknown state should not transition to any state")
	}
	if unknown.CanTransitionTo(HandoffStateSubmitted) {
		t.Error("unknown state should not transition to submitted")
	}
}

func TestHandoffStateString(t *testing.T) {
	cases := []struct {
		state HandoffState
		want  string
	}{
		{HandoffStateCreated, "created"},
		{HandoffStateSubmitted, "submitted"},
		{HandoffStateAccepted, "accepted"},
		{HandoffStateInProgress, "in-progress"},
		{HandoffStateCompleted, "completed"},
		{HandoffStateRejected, "rejected"},
		{HandoffStateCancelled, "cancelled"},
		{HandoffStateFailed, "failed"},
	}

	for _, tc := range cases {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("HandoffState(%q).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestHandoffStateSelfTransitions(t *testing.T) {
	states := []HandoffState{
		HandoffStateCreated, HandoffStateSubmitted, HandoffStateAccepted,
		HandoffStateInProgress,
	}

	for _, s := range states {
		if s.CanTransitionTo(s) {
			t.Errorf("state %q should not be able to transition to itself", s)
		}
	}
}
