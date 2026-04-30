package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalhealth "ec-framework/ec_framework/runtime_go/internal/health"
	internallifecycle "ec-framework/ec_framework/runtime_go/internal/lifecycle"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func NewMux(stateStore internalstore.StateStore) *http.ServeMux {
	return NewMuxWithOrchestrator(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore))
}

func NewMuxWithOrchestrator(stateStore internalstore.StateStore, orchestrator internaltasks.Orchestrator) *http.ServeMux {
	return NewMuxWithManagers(stateStore, orchestrator, nil, nil)
}

func NewMuxWithManagers(
	stateStore internalstore.StateStore,
	orchestrator internaltasks.Orchestrator,
	lifecycleManager internallifecycle.Manager,
	healthManager internalhealth.Manager,
) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var request contractsingress.IngressRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.RequestID == "" || request.TraceID == "" || request.IntentKind == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		task := buildTaskFromIngress(request)
		createdTask, err := orchestrator.CreateTask(r.Context(), task)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		response := contractsingress.IngressResult{
			Type:    contractsingress.IngressResultAccepted,
			TaskID:  createdTask.TaskID,
			Message: "ingress accepted",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(response)
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := strings.TrimPrefix(r.URL.Path, "/ingress/")
		task, err := orchestrator.GetTask(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"task_id":       task.TaskID,
			"trace_id":      task.TraceID,
			"current_state":              task.CurrentState,
			"task_type":                  task.TaskType,
			"coordination_owner_node_id":  task.CoordinationOwnerNodeID,
			"coordination_owner_agent_id": task.CoordinationOwnerAgentID,
			"execution_owner_node_id":     task.ExecutionOwnerNodeID,
			"execution_owner_agent_id":    task.ExecutionOwnerAgentID,
			"current_handoff_id":          task.CurrentHandoffID,
		})
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/ingress/"), "/supplemental")
		task, err := stateStore.GetTask(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := orchestrator.ApplySupplementalInput(r.Context(), task.TaskID, payload); err != nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
		updatedTask, err := stateStore.GetTask(r.Context(), task.TaskID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"task_id":       updatedTask.TaskID,
			"current_state": updatedTask.CurrentState,
		})
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/ingress/"), "/result")
		task, err := stateStore.GetTask(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var payload struct {
			ResultType string           `json:"result_type"`
			Summary    string           `json:"summary"`
			Outputs    []map[string]any `json:"outputs"`
			Actor      string           `json:"actor"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if task.OwnerNodeID != "" && payload.Actor != task.OwnerNodeID {
			w.WriteHeader(http.StatusConflict)
			return
		}
		if err := orchestrator.RecordTaskResult(r.Context(), task.TaskID, contractsruntime.TaskResult{
			ResultType: payload.ResultType,
			Summary:    payload.Summary,
			Outputs:    payload.Outputs,
		}, payload.Actor); err != nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
		updatedTask, err := stateStore.GetTask(r.Context(), task.TaskID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"task_id":       task.TaskID,
			"current_state": updatedTask.CurrentState,
		})
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/ingress/"), "/cancel")
		task, err := stateStore.GetTask(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := orchestrator.CancelTask(r.Context(), task.TaskID); err != nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
		// If task was dispatched to an adapter (has an owner node), record a
		// soft-cancel-rejected event.  This signals to the Watchdog that the
		// adapter may not have actually stopped processing, since the runtime
		// cannot confirm the adapter honoured the cancel request.
		if task.OwnerNodeID != "" {
			_ = orchestrator.RecordAdapterEvent(r.Context(), task.TaskID, "task_cancel_soft_rejected", map[string]any{
				"task_id": task.TaskID,
				"reason":  "adapter cancel not confirmed",
			}, "runtime")
		}
		updatedTask, err := stateStore.GetTask(r.Context(), task.TaskID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"task_id":       updatedTask.TaskID,
			"current_state": updatedTask.CurrentState,
		})
	})

	// GET /tasks — with optional state, limit, offset query params
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		state := r.URL.Query().Get("state")
		limit := 0
		offset := 0
		if l := r.URL.Query().Get("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil && n > 0 {
				limit = n
			}
		}
		if o := r.URL.Query().Get("offset"); o != "" {
			if n, err := strconv.Atoi(o); err == nil && n > 0 {
				offset = n
			}
		}
		var tasks []contractsruntime.RuntimeTask
		var err error
		if state != "" || limit > 0 || offset > 0 {
			tasks, err = stateStore.ListTasksFiltered(r.Context(), state, limit, offset)
		} else {
			tasks, err = stateStore.ListTasks(r.Context())
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(tasks)
	})

	// GET /tasks/stats
	mux.HandleFunc("/tasks/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		tasks, err := stateStore.ListTasks(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		stats := map[string]int{"total": len(tasks)}
		for _, t := range tasks {
			stats[t.CurrentState]++
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(stats)
	})

	// GET /tasks/{id}/events | /tasks/{id}/handoffs
	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		remainder := strings.TrimPrefix(r.URL.Path, "/tasks/")
		if remainder == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if strings.HasSuffix(remainder, "/handoffs") {
			taskID := strings.TrimSuffix(remainder, "/handoffs")
			handoffs, err := stateStore.ListHandoffsForTask(r.Context(), taskID)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(handoffs)
			return
		}
		taskID := remainder
		if strings.HasSuffix(remainder, "/events") {
			taskID = strings.TrimSuffix(remainder, "/events")
		}
		events, err := stateStore.QueryEvents(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(events)
	})

	// GET /handoffs/{id}
	mux.HandleFunc("/handoffs/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		handoffID := strings.TrimPrefix(r.URL.Path, "/handoffs/")
		if handoffID == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		handoff, err := stateStore.GetHandoff(r.Context(), handoffID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(handoff)
	})

	// GET /health/aggregate
	mux.HandleFunc("/health/aggregate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		nodes, err := stateStore.ListNodes(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		type summary struct {
			Total     int `json:"total"`
			Healthy   int `json:"healthy"`
			Degraded  int `json:"degraded"`
			Unhealthy int `json:"unhealthy"`
			Unknown   int `json:"unknown"`
		}
		var s summary
		s.Total = len(nodes)
		for _, n := range nodes {
			switch n.HealthState {
			case "healthy":
				s.Healthy++
			case "degraded":
				s.Degraded++
			case "unhealthy":
				s.Unhealthy++
			default:
				s.Unknown++
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(s)
	})

	if lifecycleManager != nil && healthManager != nil {
		registerNodeRoutes(mux, stateStore, lifecycleManager, healthManager)
	}

	return mux
}

func registerNodeRoutes(
	mux *http.ServeMux,
	stateStore internalstore.StateStore,
	lifecycleManager internallifecycle.Manager,
	healthManager internalhealth.Manager,
) {
	// GET /nodes — with optional lifecycle_state, health_state query params
	mux.HandleFunc("/nodes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		lifecycleState := r.URL.Query().Get("lifecycle_state")
		healthState := r.URL.Query().Get("health_state")
		var nodes []contractsnode.NodeRecord
		var err error
		if lifecycleState != "" || healthState != "" {
			nodes, err = stateStore.ListNodesFiltered(r.Context(), lifecycleState, healthState)
		} else {
			nodes, err = stateStore.ListNodes(r.Context())
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(nodes)
	})

	// GET /nodes/stats
	mux.HandleFunc("/nodes/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		nodes, err := stateStore.ListNodes(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		stats := map[string]int{"total": len(nodes)}
		for _, n := range nodes {
			stats[n.LifecycleState]++
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(stats)
	})

	mux.HandleFunc("/nodes/", func(w http.ResponseWriter, r *http.Request) {
		remainder := strings.TrimPrefix(r.URL.Path, "/nodes/")
		if remainder == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if strings.HasSuffix(remainder, "/join") && r.Method == http.MethodPost {
			nodeID := strings.TrimSuffix(remainder, "/join")
			var node contractsnode.NodeRecord
			if err := json.NewDecoder(r.Body).Decode(&node); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			node.NodeID = nodeID
			if err := lifecycleManager.Join(r.Context(), node); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if strings.HasSuffix(remainder, "/leave") && r.Method == http.MethodPost {
			nodeID := strings.TrimSuffix(remainder, "/leave")
			if err := lifecycleManager.Leave(r.Context(), nodeID); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if strings.HasSuffix(remainder, "/health") && r.Method == http.MethodGet {
			nodeID := strings.TrimSuffix(remainder, "/health")
			healthState, err := healthManager.GetHealth(r.Context(), nodeID)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"node_id":      nodeID,
				"health_state": string(healthState),
			})
			return
		}

		if strings.HasSuffix(remainder, "/health") && r.Method == http.MethodPost {
			nodeID := strings.TrimSuffix(remainder, "/health")
			var body struct {
				HealthState contractsnode.NodeHealthState `json:"health_state"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body.HealthState == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err := healthManager.UpdateHealth(r.Context(), nodeID, body.HealthState); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if strings.HasSuffix(remainder, "/drain") && r.Method == http.MethodPost {
			nodeID := strings.TrimSuffix(remainder, "/drain")
			if err := lifecycleManager.Drain(r.Context(), nodeID); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			if err := stateStore.SaveGovernanceRecord(r.Context(), contractsgovernance.GovernanceRecord{
				RecordID:   fmt.Sprintf("gov-%d", time.Now().UnixNano()),
				Action:     contractsgovernance.ActionNodeIsolate,
				TargetType: "node",
				TargetID:   nodeID,
				Actor:      "runtime",
				Status:     "executed",
				Reason:     "node drain",
				ProposedAt: time.Now().UTC(),
				ExecutedAt: timePtr(time.Now().UTC()),
			}); err != nil {
				slog.Error("governance record save failed after drain", "node_id", nodeID, "error", err)
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if strings.HasSuffix(remainder, "/replace") && r.Method == http.MethodPost {
			nodeID := strings.TrimSuffix(remainder, "/replace")
			var body struct {
				ReplacementNodeID string `json:"replacement_node_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body.ReplacementNodeID == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err := lifecycleManager.Replace(r.Context(), nodeID, body.ReplacementNodeID); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			if err := stateStore.SaveGovernanceRecord(r.Context(), contractsgovernance.GovernanceRecord{
				RecordID:   fmt.Sprintf("gov-%d", time.Now().UnixNano()),
				Action:     contractsgovernance.ActionNodeReplace,
				TargetType: "node",
				TargetID:   nodeID,
				Actor:      "runtime",
				Status:     "executed",
				Reason:     fmt.Sprintf("replaced by %s", body.ReplacementNodeID),
				ProposedAt: time.Now().UTC(),
				ExecutedAt: timePtr(time.Now().UTC()),
			}); err != nil {
				slog.Error("governance record save failed after replace", "node_id", nodeID, "error", err)
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if strings.HasSuffix(remainder, "/retire") && r.Method == http.MethodPost {
			nodeID := strings.TrimSuffix(remainder, "/retire")
			if err := lifecycleManager.Retire(r.Context(), nodeID); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			if err := stateStore.SaveGovernanceRecord(r.Context(), contractsgovernance.GovernanceRecord{
				RecordID:   fmt.Sprintf("gov-%d", time.Now().UnixNano()),
				Action:     contractsgovernance.ActionForceLeave,
				TargetType: "node",
				TargetID:   nodeID,
				Actor:      "runtime",
				Status:     "executed",
				Reason:     "node retire",
				ProposedAt: time.Now().UTC(),
				ExecutedAt: timePtr(time.Now().UTC()),
			}); err != nil {
				slog.Error("governance record save failed after retire", "node_id", nodeID, "error", err)
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if r.Method == http.MethodGet {
			node, err := stateStore.GetNode(r.Context(), remainder)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(node)
			return
		}

		w.WriteHeader(http.StatusMethodNotAllowed)
	})
}

func timePtr(t time.Time) *time.Time { return &t }
