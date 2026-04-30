package state

import "testing"

func TestTaskExecutionStateValidTransitions(t *testing.T) {
	cases := []struct {
		from TaskExecutionState
		to   TaskExecutionState
		want bool
	}{
		{TaskStateCreated, TaskStateInProgress, true},
		{TaskStateCreated, TaskStateCancelled, true},
		{TaskStateCreated, TaskStateFailed, true},
		{TaskStateCreated, TaskStateCompleted, false},
		{TaskStateInProgress, TaskStateInputRequired, true},
		{TaskStateInProgress, TaskStateCompleted, true},
		{TaskStateInProgress, TaskStateCancelled, true},
		{TaskStateInProgress, TaskStateFailed, true},
		{TaskStateInputRequired, TaskStateInProgress, true},
		{TaskStateInputRequired, TaskStateCancelled, true},
		{TaskStateInputRequired, TaskStateFailed, true},
		{TaskStateCompleted, TaskStateInProgress, false},
		{TaskStateCancelled, TaskStateCreated, false},
		{TaskStateFailed, TaskStateCreated, false},
	}

	for _, tc := range cases {
		if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
			t.Fatalf("transition %q -> %q = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestTaskExecutionStateStringValues(t *testing.T) {
	cases := map[TaskExecutionState]string{
		TaskStateCreated:       "created",
		TaskStateInProgress:    "in-progress",
		TaskStateInputRequired: "input-required",
		TaskStateCompleted:     "completed",
		TaskStateCancelled:     "cancelled",
		TaskStateFailed:        "failed",
	}

	for state, want := range cases {
		if got := state.String(); got != want {
			t.Fatalf("state %v string = %q, want %q", state, got, want)
		}
	}
}
