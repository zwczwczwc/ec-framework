package store

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

// ---------------------------------------------------------------------------
// Existing tests (preserved)
// ---------------------------------------------------------------------------

func TestMemoryStateStoreSavesAndGetsTask(t *testing.T) {
	stateStore := NewMemoryStateStore()
	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "created",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}

	if storedTask.TaskID != task.TaskID {
		t.Fatalf("expected task id %q, got %q", task.TaskID, storedTask.TaskID)
	}
}

func TestMemoryStateStoreListsAndDeletesNodes(t *testing.T) {
	stateStore := NewMemoryStateStore()
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-1",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Hermes Node",
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	nodes, err := stateStore.ListNodes(ctx)
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}

	if err := stateStore.DeleteNode(ctx, node.NodeID); err != nil {
		t.Fatalf("DeleteNode returned error: %v", err)
	}

	nodes, err = stateStore.ListNodes(ctx)
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 0 {
		t.Fatalf("expected 0 nodes after deletion, got %d", len(nodes))
	}
}

func TestMemoryStateStoreListHandoffsForTask(t *testing.T) {
	stateStore := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	handoff1 := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-1-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-a",
		TargetNodeID: "node-b",
		HandoffState: "submitted",
		CreatedAt:    now,
	}
	handoff2 := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-1-2",
		ParentTaskID: "task-1",
		SourceNodeID: "node-b",
		TargetNodeID: "node-c",
		HandoffState: "submitted",
		CreatedAt:    now.Add(time.Second),
	}
	handoff3 := contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-2-1",
		ParentTaskID: "task-2",
		SourceNodeID: "node-a",
		TargetNodeID: "node-b",
		HandoffState: "submitted",
		CreatedAt:    now,
	}

	t.Run("returns empty slice when no handoffs exist for task", func(t *testing.T) {
		results, err := stateStore.ListHandoffsForTask(ctx, "nonexistent-task")
		if err != nil {
			t.Fatalf("ListHandoffsForTask returned error: %v", err)
		}
		if len(results) != 0 {
			t.Fatalf("expected 0 handoffs, got %d", len(results))
		}
	})

	if err := stateStore.SaveHandoff(ctx, handoff1); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	if err := stateStore.SaveHandoff(ctx, handoff2); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	if err := stateStore.SaveHandoff(ctx, handoff3); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	t.Run("returns only handoffs matching the given task", func(t *testing.T) {
		results, err := stateStore.ListHandoffsForTask(ctx, "task-1")
		if err != nil {
			t.Fatalf("ListHandoffsForTask returned error: %v", err)
		}
		if len(results) != 2 {
			t.Fatalf("expected 2 handoffs for task-1, got %d", len(results))
		}
		for _, h := range results {
			if h.ParentTaskID != "task-1" {
				t.Fatalf("expected ParentTaskID task-1, got %q", h.ParentTaskID)
			}
		}
	})

	t.Run("returns single handoff when only one exists for task", func(t *testing.T) {
		results, err := stateStore.ListHandoffsForTask(ctx, "task-2")
		if err != nil {
			t.Fatalf("ListHandoffsForTask returned error: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 handoff for task-2, got %d", len(results))
		}
		if results[0].HandoffID != "handoff-task-2-1" {
			t.Fatalf("expected handoff ID handoff-task-2-1, got %q", results[0].HandoffID)
		}
	})
}

// ---------------------------------------------------------------------------
// New comprehensive tests for MemoryStateStore
// ---------------------------------------------------------------------------

func TestMemoryStateStoreGetNodeNotFound(t *testing.T) {
	store := NewMemoryStateStore()
	_, err := store.GetNode(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent node, got nil")
	}
	if err.Error() != "not found" {
		t.Fatalf("expected 'not found' error, got %q", err.Error())
	}
}

func TestMemoryStateStoreGetTaskNotFound(t *testing.T) {
	store := NewMemoryStateStore()
	_, err := store.GetTask(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent task, got nil")
	}
	if err.Error() != "not found" {
		t.Fatalf("expected 'not found' error, got %q", err.Error())
	}
}

func TestMemoryStateStoreGetHandoffNotFound(t *testing.T) {
	store := NewMemoryStateStore()
	_, err := store.GetHandoff(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent handoff, got nil")
	}
	if err.Error() != "not found" {
		t.Fatalf("expected 'not found' error, got %q", err.Error())
	}
}

func TestMemoryStateStoreDeleteNodeNonExistent(t *testing.T) {
	store := NewMemoryStateStore()
	// Deleting a non-existent key should not error (idempotent delete)
	err := store.DeleteNode(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("expected no error when deleting nonexistent node, got %v", err)
	}
}

func TestMemoryStateStoreListNodesOrdering(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	// Insert nodes in non-alphabetical order
	ids := []string{"charlie", "alpha", "bravo"}
	for _, id := range ids {
		node := contractsnode.NodeRecord{
			NodeID:      id,
			CompanyID:   "company-1",
			NodeKind:    "agent",
			AdapterType: "hermes",
			DisplayName: id,
		}
		if err := store.SaveNode(ctx, node); err != nil {
			t.Fatalf("SaveNode returned error: %v", err)
		}
	}

	nodes, err := store.ListNodes(ctx)
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(nodes))
	}

	// Verify alphabetical ordering
	gotOrder := make([]string, len(nodes))
	for i, n := range nodes {
		gotOrder[i] = n.NodeID
	}
	expectedOrder := []string{"alpha", "bravo", "charlie"}
	for i, got := range gotOrder {
		if got != expectedOrder[i] {
			t.Fatalf("node at position %d: expected %q, got %q", i, expectedOrder[i], got)
		}
	}
}

func TestMemoryStateStoreListNodesEmpty(t *testing.T) {
	store := NewMemoryStateStore()
	nodes, err := store.ListNodes(context.Background())
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 0 {
		t.Fatalf("expected 0 nodes from empty store, got %d", len(nodes))
	}
}

func TestMemoryStateStoreSaveNodeOverwrite(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-1",
		DisplayName: "Original",
	}
	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	// Overwrite with updated display name
	updated := contractsnode.NodeRecord{
		NodeID:      "node-1",
		DisplayName: "Updated",
	}
	if err := store.SaveNode(ctx, updated); err != nil {
		t.Fatalf("SaveNode (overwrite) returned error: %v", err)
	}

	got, err := store.GetNode(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if got.DisplayName != "Updated" {
		t.Fatalf("expected DisplayName 'Updated', got %q", got.DisplayName)
	}
}

func TestMemoryStateStoreSaveTaskOverwrite(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		CurrentState: "created",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if err := store.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	updated := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		CurrentState: "running",
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    time.Now().UTC(),
	}
	if err := store.SaveTask(ctx, updated); err != nil {
		t.Fatalf("SaveTask (overwrite) returned error: %v", err)
	}

	got, err := store.GetTask(ctx, "task-1")
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if got.CurrentState != "running" {
		t.Fatalf("expected CurrentState 'running', got %q", got.CurrentState)
	}
}

func TestMemoryStateStoreSaveHandoffAndGet(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "ho-1",
		ParentTaskID: "task-1",
		SourceNodeID: "node-a",
		TargetNodeID: "node-b",
		HandoffState: "submitted",
		CreatedAt:    now,
	}
	if err := store.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	got, err := store.GetHandoff(ctx, "ho-1")
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if got.HandoffID != "ho-1" {
		t.Fatalf("expected HandoffID 'ho-1', got %q", got.HandoffID)
	}
	if got.ParentTaskID != "task-1" {
		t.Fatalf("expected ParentTaskID 'task-1', got %q", got.ParentTaskID)
	}
}

func TestMemoryStateStoreAppendEventAndQuery(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	event1 := contractsruntime.TaskEvent{
		EventID:   "evt-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "created",
		EventTime: now,
		Payload:   map[string]any{"key": "value1"},
		Actor:     "system",
	}
	event2 := contractsruntime.TaskEvent{
		EventID:   "evt-2",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "assigned",
		EventTime: now.Add(time.Second),
		Payload:   map[string]any{"key": "value2"},
		Actor:     "orchestrator",
	}

	if err := store.AppendEvent(ctx, event1); err != nil {
		t.Fatalf("AppendEvent (1) returned error: %v", err)
	}
	if err := store.AppendEvent(ctx, event2); err != nil {
		t.Fatalf("AppendEvent (2) returned error: %v", err)
	}

	events, err := store.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].EventID != "evt-1" {
		t.Fatalf("expected first event ID 'evt-1', got %q", events[0].EventID)
	}
	if events[1].EventID != "evt-2" {
		t.Fatalf("expected second event ID 'evt-2', got %q", events[1].EventID)
	}
}

func TestMemoryStateStoreQueryEventsEmpty(t *testing.T) {
	store := NewMemoryStateStore()
	events, err := store.QueryEvents(context.Background(), "nonexistent-task")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0 events for nonexistent task, got %d", len(events))
	}
}

func TestMemoryStateStoreQueryEventsReturnsCopy(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	event := contractsruntime.TaskEvent{
		EventID:   "evt-1",
		TaskID:    "task-1",
		EventType: "created",
		EventTime: now,
		Payload:   map[string]any{"key": "original"},
	}
	if err := store.AppendEvent(ctx, event); err != nil {
		t.Fatalf("AppendEvent returned error: %v", err)
	}

	events, err := store.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}

	// Mutate the returned slice
	events[0].EventType = "mutated"

	// Re-query and verify original is untouched
	events2, err := store.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents (2) returned error: %v", err)
	}
	if events2[0].EventType != "created" {
		t.Fatalf("expected EventType 'created' after mutation of copy, got %q", events2[0].EventType)
	}
}

func TestMemoryStateStoreConcurrentAccess(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	const goroutines = 50

	var wg sync.WaitGroup
	wg.Add(goroutines * 4) // 4 operation types

	// Concurrent SaveNode
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			node := contractsnode.NodeRecord{
				NodeID:      fmt.Sprintf("node-%d", i),
				CompanyID:   "company-1",
				NodeKind:    "agent",
				AdapterType: "hermes",
				DisplayName: fmt.Sprintf("Node %d", i),
			}
			_ = store.SaveNode(ctx, node)
		}(i)
	}

	// Concurrent SaveTask
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			task := contractsruntime.RuntimeTask{
				TaskID:       fmt.Sprintf("task-%d", i),
				CurrentState: "created",
				CreatedAt:    time.Now().UTC(),
				UpdatedAt:    time.Now().UTC(),
			}
			_ = store.SaveTask(ctx, task)
		}(i)
	}

	// Concurrent AppendEvent
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			event := contractsruntime.TaskEvent{
				EventID:   fmt.Sprintf("evt-%d", i),
				TaskID:    "shared-task",
				EventType: "created",
				EventTime: time.Now().UTC(),
			}
			_ = store.AppendEvent(ctx, event)
		}(i)
	}

	// Concurrent reads
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			_, _ = store.GetNode(ctx, fmt.Sprintf("node-%d", i))
			_, _ = store.GetTask(ctx, fmt.Sprintf("task-%d", i))
			_, _ = store.ListNodes(ctx)
			_, _ = store.QueryEvents(ctx, "shared-task")
		}(i)
	}

	wg.Wait()

	// Verify all writes succeeded
	nodes, err := store.ListNodes(ctx)
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != goroutines {
		t.Fatalf("expected %d nodes, got %d", goroutines, len(nodes))
	}

	events, err := store.QueryEvents(ctx, "shared-task")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != goroutines {
		t.Fatalf("expected %d events, got %d", goroutines, len(events))
	}
}

func TestMemoryStateStoreNodeWithCapabilityProfile(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	node := contractsnode.NodeRecord{
		NodeID:      "node-cp",
		CompanyID:   "company-1",
		NodeKind:    "agent",
		AdapterType: "hermes",
		DisplayName: "Node With Capabilities",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:         "cap-1",
			CapabilityKind:       "llm",
			InputContractSummary: "text input",
			OutputContractSummary: "text output",
			Constraints:          map[string]string{"max_tokens": "4096"},
			ProtocolSupport:      []string{"http", "grpc"},
		},
		LifecycleState: "active",
		HealthState:    "healthy",
	}

	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	got, err := store.GetNode(ctx, "node-cp")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if got.CapabilityProfile.CapabilityID != "cap-1" {
		t.Fatalf("expected CapabilityID 'cap-1', got %q", got.CapabilityProfile.CapabilityID)
	}
	if got.CapabilityProfile.CapabilityKind != "llm" {
		t.Fatalf("expected CapabilityKind 'llm', got %q", got.CapabilityProfile.CapabilityKind)
	}
	if len(got.CapabilityProfile.ProtocolSupport) != 2 {
		t.Fatalf("expected 2 protocol support entries, got %d", len(got.CapabilityProfile.ProtocolSupport))
	}
}

func TestMemoryStateStoreHandoffWithPackage(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	handoff := contractshandoff.HandoffRecord{
		HandoffID:     "ho-pkg",
		ParentTaskID:  "task-1",
		SourceNodeID:  "node-a",
		TargetNodeID:  "node-b",
		HandoffPackage: map[string]any{"context": "some data", "priority": float64(1)},
		HandoffState:  "submitted",
		CreatedAt:     now,
	}

	if err := store.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	got, err := store.GetHandoff(ctx, "ho-pkg")
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if got.HandoffPackage["context"] != "some data" {
		t.Fatalf("expected HandoffPackage context 'some data', got %v", got.HandoffPackage["context"])
	}
}

func TestMemoryStateStoreTaskWithFullFields(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-full",
		TraceID:         "trace-full",
		CompanyID:       "company-1",
		OriginRequestID: "req-1",
		TaskType:        "analysis",
		TaskContext: contractsruntime.TaskContext{
			Goal:          "Analyze data",
			InputPayload:  map[string]any{"dataset": "sales_q1"},
			SourceSummary: "User request",
		},
		Constraints:      map[string]string{"timeout": "30s"},
		CurrentState:     "running",
		OwnerNodeID:      "node-1",
		MainAgentBinding: "hermes-1",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := store.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	got, err := store.GetTask(ctx, "task-full")
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	if got.TaskType != "analysis" {
		t.Fatalf("expected TaskType 'analysis', got %q", got.TaskType)
	}
	if got.TaskContext.Goal != "Analyze data" {
		t.Fatalf("expected TaskContext.Goal 'Analyze data', got %q", got.TaskContext.Goal)
	}
	if got.Constraints["timeout"] != "30s" {
		t.Fatalf("expected Constraints timeout '30s', got %q", got.Constraints["timeout"])
	}
	if got.OwnerNodeID != "node-1" {
		t.Fatalf("expected OwnerNodeID 'node-1', got %q", got.OwnerNodeID)
	}
}

func TestMemoryStateStoreEventWithPayload(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	event := contractsruntime.TaskEvent{
		EventID:   "evt-payload",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		HandoffID: "ho-1",
		NodeID:    "node-1",
		EventType: "state_changed",
		EventTime: now,
		Payload:   map[string]any{"from": "created", "to": "running"},
		Actor:     "orchestrator",
	}

	if err := store.AppendEvent(ctx, event); err != nil {
		t.Fatalf("AppendEvent returned error: %v", err)
	}

	events, err := store.QueryEvents(ctx, "task-1")
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Payload["from"] != "created" {
		t.Fatalf("expected Payload from 'created', got %v", events[0].Payload["from"])
	}
	if events[0].HandoffID != "ho-1" {
		t.Fatalf("expected HandoffID 'ho-1', got %q", events[0].HandoffID)
	}
	if events[0].NodeID != "node-1" {
		t.Fatalf("expected NodeID 'node-1', got %q", events[0].NodeID)
	}
}

func TestMemoryStateStoreNodeWithTimestamps(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()

	node := contractsnode.NodeRecord{
		NodeID:          "node-ts",
		CompanyID:       "company-1",
		NodeKind:        "agent",
		AdapterType:     "hermes",
		DisplayName:     "Node With Timestamps",
		LifecycleState:  "active",
		HealthState:     "healthy",
		LastHeartbeatAt: &now,
		LastSeenAt:      &now,
	}

	if err := store.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	got, err := store.GetNode(ctx, "node-ts")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if got.LastHeartbeatAt == nil || !got.LastHeartbeatAt.Equal(now) {
		t.Fatalf("expected LastHeartbeatAt %v, got %v", now, got.LastHeartbeatAt)
	}
	if got.LastSeenAt == nil || !got.LastSeenAt.Equal(now) {
		t.Fatalf("expected LastSeenAt %v, got %v", now, got.LastSeenAt)
	}
}

func TestMemoryStoreSavesAndLoadsAgentCatalog(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	catalog := []contractsnode.AgentAdvertisement{{
		AgentID:         "reviewer-alpha",
		DisplayName:     "Reviewer Alpha",
		DepartmentScope: []string{"code-review"},
		Targetable:      true,
	}}

	if err := store.SaveNodeAgentCatalog(ctx, "openclaw-node", "v1", catalog); err != nil {
		t.Fatalf("SaveNodeAgentCatalog failed: %v", err)
	}

	version, loaded, err := store.GetNodeAgentCatalog(ctx, "openclaw-node")
	if err != nil {
		t.Fatalf("GetNodeAgentCatalog failed: %v", err)
	}
	if version != "v1" || len(loaded) != 1 {
		t.Fatalf("unexpected catalog result: version=%s len=%d", version, len(loaded))
	}
	if loaded[0].AgentID != "reviewer-alpha" {
		t.Fatalf("expected agent ID 'reviewer-alpha', got %q", loaded[0].AgentID)
	}
	if !loaded[0].Targetable {
		t.Fatal("expected agent to be targetable")
	}
}

func TestMemoryStoreGetNodeAgentCatalogNotFound(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	_, _, err := store.GetNodeAgentCatalog(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent catalog, got nil")
	}
}

func TestMemoryStoreSaveNodeAgentCatalogOverwrite(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()

	catalog := []contractsnode.AgentAdvertisement{{
		AgentID: "agent-v1",
	}}
	if err := store.SaveNodeAgentCatalog(ctx, "node-1", "v1", catalog); err != nil {
		t.Fatalf("SaveNodeAgentCatalog (v1) failed: %v", err)
	}

	catalogV2 := []contractsnode.AgentAdvertisement{{
		AgentID: "agent-v2",
	}}
	if err := store.SaveNodeAgentCatalog(ctx, "node-1", "v2", catalogV2); err != nil {
		t.Fatalf("SaveNodeAgentCatalog (v2) failed: %v", err)
	}

	version, loaded, err := store.GetNodeAgentCatalog(ctx, "node-1")
	if err != nil {
		t.Fatalf("GetNodeAgentCatalog failed: %v", err)
	}
	if version != "v2" {
		t.Fatalf("expected version v2, got %s", version)
	}
	if loaded[0].AgentID != "agent-v2" {
		t.Fatalf("expected agent ID 'agent-v2', got %q", loaded[0].AgentID)
	}
}

func TestMemoryStateStoreHandoffWithCompletedAt(t *testing.T) {
	store := NewMemoryStateStore()
	ctx := context.Background()
	now := time.Now().UTC()
	completedAt := now.Add(5 * time.Minute)

	handoff := contractshandoff.HandoffRecord{
		HandoffID:    "ho-completed",
		ParentTaskID: "task-1",
		SourceNodeID: "node-a",
		TargetNodeID: "node-b",
		HandoffState: "completed",
		CreatedAt:    now,
		CompletedAt:  &completedAt,
	}

	if err := store.SaveHandoff(ctx, handoff); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}

	got, err := store.GetHandoff(ctx, "ho-completed")
	if err != nil {
		t.Fatalf("GetHandoff returned error: %v", err)
	}
	if got.CompletedAt == nil || !got.CompletedAt.Equal(completedAt) {
		t.Fatalf("expected CompletedAt %v, got %v", completedAt, got.CompletedAt)
	}
}
