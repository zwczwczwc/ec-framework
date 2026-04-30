package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	contractsmeta "ec-framework/ec_framework/runtime_go/contracts/meta"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractspkg "ec-framework/ec_framework/runtime_go/contracts/pkg"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	discovery "ec-framework/ec_framework/runtime_go/internal/discovery"
	"ec-framework/ec_framework/runtime_go/internal/dispatch"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalgovernance "ec-framework/ec_framework/runtime_go/internal/governance"
	internalhealth "ec-framework/ec_framework/runtime_go/internal/health"
	internalinstall "ec-framework/ec_framework/runtime_go/internal/install"
	internallifecycle "ec-framework/ec_framework/runtime_go/internal/lifecycle"
	internalregistry "ec-framework/ec_framework/runtime_go/internal/registry"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
	internaladmission "ec-framework/ec_framework/runtime_go/internal/admission"
	internalworkflow "ec-framework/ec_framework/runtime_go/internal/workflow"
)

type LiveRuntime struct {
	StateStore       internalstore.StateStore
	Orchestrator     internaltasks.Orchestrator
	Dispatch         *dispatch.Service
	EventConsumer    *dispatch.AdapterEventConsumer
	InstallService   *internalinstall.Service
	Mux              *http.ServeMux
	AdapterMap       map[string]internaladapters.Adapter
	LifecycleManager internallifecycle.Manager
	HealthManager    internalhealth.Manager
}

func NewLiveRuntime(ctx context.Context, stateStore internalstore.StateStore) (*LiveRuntime, error) {
	return NewLiveRuntimeWithAdapters(ctx, stateStore, nil)
}

func NewLiveRuntimeWithAdapters(ctx context.Context, stateStore internalstore.StateStore, adapters map[string]internaladapters.Adapter) (*LiveRuntime, error) {
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	orchestrator.SetHooks(internalgovernance.NewAuditPersistHooks(internalgovernance.NewLoggingHooks(), stateStore))

	bus := internalevents.NewMemoryBus()
	registryService := internalregistry.NewStoreBackedService(stateStore)
	discoveryService := discovery.NewStoreBackedService(stateStore)
	resolverService := internalresolver.NewDiscoveryBackedService(discoveryService)
	lifecycleManager := internallifecycle.NewStoreBackedLifecycleManager(stateStore, orchestrator)
	healthManager := internalhealth.NewStoreBackedHealthManager(stateStore, orchestrator)

	if adapters == nil {
		hermesURL := os.Getenv("HERMES_WEBHOOK_URL")
		if hermesURL == "" {
			hermesURL = "http://127.0.0.1:18080/webhooks/runtime"
		}
		hermesSecret := os.Getenv("HERMES_WEBHOOK_SECRET")
		openclawURL := os.Getenv("OPENCLAW_BASE_URL")
		if openclawURL == "" {
			openclawURL = "http://127.0.0.1:19001"
		}
		openclawToken := os.Getenv("OPENCLAW_HOOKS_TOKEN")

		adapters = map[string]internaladapters.Adapter{
			"hermes-node":   internaladapters.NewHermesWebhookAdapterWithSecret(hermesURL, hermesSecret),
			"openclaw-node": internaladapters.NewOpenClawAdapterWithToken(openclawURL, openclawToken),
		}
	}

	nodes := []contractsnode.NodeRecord{
		{
			NodeID:      "hermes-node",
			CompanyID:   "local-dev",
			NodeKind:    "agent",
			AdapterType: "hermes-webhook",
			DisplayName: "Hermes",
			CapabilityProfile: contractsnode.CapabilityProfile{
				CapabilityID:   "conversation",
				CapabilityKind: "conversation",
			},
			LifecycleState: "registered",
			HealthState:    "healthy",
		},
		{
			NodeID:      "openclaw-node",
			CompanyID:   "local-dev",
			NodeKind:    "worker",
			AdapterType: "openclaw",
			DisplayName: "OpenClaw",
			CapabilityProfile: contractsnode.CapabilityProfile{
				CapabilityID:   "execution",
				CapabilityKind: "execution",
			},
			LifecycleState: "registered",
			HealthState:    "healthy",
		},
	}
	for _, node := range nodes {
		if err := registryService.Register(ctx, node); err != nil {
			return nil, fmt.Errorf("register node %s: %w", node.NodeID, err)
		}
		if err := lifecycleManager.Join(ctx, node); err != nil {
			return nil, fmt.Errorf("join node %s: %w", node.NodeID, err)
		}
		if adapter, ok := adapters[node.NodeID]; ok {
			desc, err := adapter.DescribeNode(ctx)
			if err == nil && len(desc.Agents) > 0 {
				var catalog []contractsnode.AgentAdvertisement
				for _, a := range desc.Agents {
					catalog = append(catalog, contractsnode.AgentAdvertisement{
						AgentID:         a.AgentID,
						DisplayName:     a.DisplayName,
						DepartmentScope: a.DepartmentScope,
						Capabilities:    a.Capabilities,
						Targetable:      a.Targetable,
					})
				}
				_ = stateStore.SaveNodeAgentCatalog(ctx, node.NodeID, "init", catalog)
			}
		}
	}

	service := dispatch.NewService(orchestrator, resolverService, dispatch.NewMapAdapterRegistry(adapters), bus, stateStore)
	consumer := dispatch.NewAdapterEventConsumer(orchestrator)
	if openclawAdapter, ok := adapters["openclaw-node"]; ok && openclawAdapter != nil {
		if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", openclawAdapter); err != nil {
			return nil, fmt.Errorf("consume openclaw-node events: %w", err)
		}
	}

	installService := internalinstall.NewService(stateStore)

	mux := NewMuxWithManagers(stateStore, orchestrator, lifecycleManager, healthManager)
	if os.Getenv("ECD_DEV_DASHBOARD") == "true" {
		registerDashboard(mux)
	}
	mux.HandleFunc("/dispatch/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := strings.TrimPrefix(r.URL.Path, "/dispatch/")
		if taskID == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := service.DispatchTask(r.Context(), taskID); err != nil {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("/callbacks/result/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := strings.TrimPrefix(r.URL.Path, "/callbacks/result/")
		if taskID == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var payload struct {
			Actor      string           `json:"actor"`
			ResultType string           `json:"result_type"`
			Summary    string           `json:"summary"`
			Outputs    []map[string]any `json:"outputs"`
			ErrorInfo  map[string]any   `json:"error_info"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		result := contractsruntime.TaskResult{
			ResultType: payload.ResultType,
			Summary:    payload.Summary,
			Outputs:    payload.Outputs,
			ErrorInfo:  payload.ErrorInfo,
		}
		// Idempotency guard: if task is already in a terminal state, accept
		// the callback silently without re-recording the result.  This prevents
		// duplicate callbacks from corrupting task state or causing 409 errors.
		existingTask, err := orchestrator.GetTask(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if isTerminalState(existingTask.CurrentState) && payload.ResultType != "input_required" {
			w.WriteHeader(http.StatusAccepted)
			return
		}

		if payload.ResultType == "input_required" {
			if err := orchestrator.RecordAdapterEvent(r.Context(), taskID, "input_required", map[string]any{"summary": payload.Summary}, payload.Actor); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			if err := service.DeliverResult(r.Context(), taskID, contractsruntime.TaskResult{ResultType: "input_required", Summary: payload.Summary}); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}
		if err := orchestrator.RecordTaskResult(r.Context(), taskID, result, payload.Actor); err != nil {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		if err := service.DeliverResult(r.Context(), taskID, result); err != nil {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})

	// Install routes
	mux.HandleFunc("/installs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body struct {
				Manifest     contractsinstall.PackageManifest `json:"manifest"`
				TargetNodeID string                           `json:"target_node_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			record, err := installService.Install(r.Context(), body.Manifest, body.TargetNodeID)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
				installNow := time.Now().UTC()
				_ = stateStore.SaveGovernanceRecord(r.Context(), contractsgovernance.GovernanceRecord{
					RecordID:   fmt.Sprintf("gov-install-%d", installNow.UnixNano()),
					Action:     "install",
					TargetType: "package",
					TargetID:   record.InstallID,
					Actor:      "installer",
					Status:     "approved",
					Reason:     "department package install",
					ProposedAt: installNow,
					ApprovedAt: &installNow,
					ApprovedBy: "auto_policy",
				})
				_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
					EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
					EventType:  "install_executed",
					Actor:      "installer",
					TargetType: "install_record",
					TargetID:   record.InstallID,
					Timestamp:  installNow,
				})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(record)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/installs/", func(w http.ResponseWriter, r *http.Request) {
		remainder := strings.TrimPrefix(r.URL.Path, "/installs/")
		if strings.HasSuffix(remainder, "/rollback") {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			installID := strings.TrimSuffix(remainder, "/rollback")
			record, err := installService.Rollback(r.Context(), installID)
			if err != nil {
				if strings.Contains(err.Error(), "already rolled back") {
					w.WriteHeader(http.StatusConflict)
				} else {
					w.WriteHeader(http.StatusNotFound)
				}
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(record)
			return
		}
		if r.Method == http.MethodGet {
			// GET /installs/?node_id=... — list filtered by node
			if r.URL.Query().Has("node_id") {
				nodeID := r.URL.Query().Get("node_id")
				records, err := stateStore.ListInstallRecordsFiltered(r.Context(), "", nodeID, 0, 0)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(records)
				return
			}
			// GET /installs/{id} — single record
			if remainder != "" {
				record, err := stateStore.GetInstallRecord(r.Context(), remainder)
				if err != nil {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(record)
				return
			}
			// GET /installs/ — list all
			records, err := stateStore.ListInstallRecords(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(records)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	// Governance, audit, package, meta-member, and workflow routes
	registerGovernanceRoutes(mux, stateStore)
	registerAuditRoutes(mux, stateStore)
	registerPackageRoutes(mux, stateStore)
	registerMetaMemberRoutes(mux, stateStore)
	registerWorkflowRoutes(mux, stateStore)
	registerAdmissionRoutes(mux, stateStore)

	// Agent-aware node views — returns agent information grouped by node
	RegisterAgentAwareRoutes(mux, adapters)

	// Discovery-backed agent search — uses stored node catalogs
	RegisterDiscoveryBackedAgentRoutes(mux, discoveryService)

	// Watchdog availability surface — reports the state of the watchdog
	// subsystem during Phase 5 externalization.  Returns "degraded" while
	// the embedded watchdog is deprecated and no external watchdog is
	// connected yet.
	mux.HandleFunc("/watchdog/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"state":   "degraded",
			"message": "embedded watchdog deprecated; external watchdog not yet connected",
		})
	})

	return &LiveRuntime{
		StateStore:       stateStore,
		Orchestrator:     orchestrator,
		Dispatch:         service,
		EventConsumer:    consumer,
		InstallService:   installService,
		Mux:              mux,
		AdapterMap:       adapters,
		LifecycleManager: lifecycleManager,
		HealthManager:    healthManager,
	}, nil
}

func registerGovernanceRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
	// GET  /governance/records — list, with optional ?action=&status= filter
	// POST /governance/records — create a governance record
	mux.HandleFunc("/governance/records", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			action := r.URL.Query().Get("action")
			status := r.URL.Query().Get("status")
			var records []contractsgovernance.GovernanceRecord
			var err error
			if action != "" || status != "" {
				records, err = stateStore.ListGovernanceRecordsFiltered(r.Context(), action, status)
			} else {
				records, err = stateStore.ListGovernanceRecords(r.Context())
			}
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(records)

		case http.MethodPost:
			var record contractsgovernance.GovernanceRecord
			if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if record.Action == "" || record.TargetID == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if record.RecordID == "" {
				record.RecordID = fmt.Sprintf("gov-%d", time.Now().UnixNano())
			}
			if record.ProposedAt.IsZero() {
				record.ProposedAt = time.Now().UTC()
			}
			if record.Status == "" {
				record.Status = "proposed"
			}
			if err := stateStore.SaveGovernanceRecord(r.Context(), record); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
				EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
				EventType:  "governance_proposed",
				Actor:      record.Actor,
				TargetType: "governance_record",
				TargetID:   record.RecordID,
				Timestamp:  record.ProposedAt,
			})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(record)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	// /governance/records/{id}/approve|reject|execute and /governance/records/{id}
	mux.HandleFunc("/governance/records/", func(w http.ResponseWriter, r *http.Request) {
		remainder := strings.TrimPrefix(r.URL.Path, "/governance/records/")
		if remainder == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// POST /governance/records/{id}/approve
		if strings.HasSuffix(remainder, "/approve") && r.Method == http.MethodPost {
			recordID := strings.TrimSuffix(remainder, "/approve")
			record, err := stateStore.GetGovernanceRecord(r.Context(), recordID)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if record.Status != "proposed" {
				w.WriteHeader(http.StatusConflict)
				return
			}
			var body struct {
				ApprovedBy string `json:"approved_by"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			now := time.Now().UTC()
			record.Status = "approved"
			record.ApprovedAt = &now
			record.ApprovedBy = body.ApprovedBy
			if err := stateStore.SaveGovernanceRecord(r.Context(), record); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
				EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
				EventType:  "governance_approved",
				Actor:      body.ApprovedBy,
				TargetType: "governance_record",
				TargetID:   recordID,
				Timestamp:  now,
			})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(record)
			return
		}

		// POST /governance/records/{id}/reject
		if strings.HasSuffix(remainder, "/reject") && r.Method == http.MethodPost {
			recordID := strings.TrimSuffix(remainder, "/reject")
			record, err := stateStore.GetGovernanceRecord(r.Context(), recordID)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if record.Status != "proposed" {
				w.WriteHeader(http.StatusConflict)
				return
			}
			var body struct {
				ApprovedBy string `json:"approved_by"`
				Reason     string `json:"reason"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			now := time.Now().UTC()
			record.Status = "rejected"
			record.ApprovedAt = &now
			record.ApprovedBy = body.ApprovedBy
			if body.Reason != "" {
				record.Reason = body.Reason
			}
			if err := stateStore.SaveGovernanceRecord(r.Context(), record); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
				EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
				EventType:  "governance_rejected",
				Actor:      body.ApprovedBy,
				TargetType: "governance_record",
				TargetID:   recordID,
				Timestamp:  now,
			})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(record)
			return
		}

		// POST /governance/records/{id}/execute
		if strings.HasSuffix(remainder, "/execute") && r.Method == http.MethodPost {
			recordID := strings.TrimSuffix(remainder, "/execute")
			record, err := stateStore.GetGovernanceRecord(r.Context(), recordID)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if record.Status != "approved" {
				w.WriteHeader(http.StatusConflict)
				return
			}
			var body struct {
				Result string `json:"result"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			now := time.Now().UTC()
			record.Status = "executed"
			record.ExecutedAt = &now
			record.Result = body.Result
			if err := stateStore.SaveGovernanceRecord(r.Context(), record); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
				EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
				EventType:  "governance_executed",
				Actor:      record.ApprovedBy,
				TargetType: "governance_record",
				TargetID:   recordID,
				Timestamp:  now,
			})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(record)
			return
		}

		// GET /governance/records/{id}
		if r.Method == http.MethodGet {
			record, err := stateStore.GetGovernanceRecord(r.Context(), remainder)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(record)
			return
		}

		w.WriteHeader(http.StatusMethodNotAllowed)
	})
}

func registerAuditRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
	mux.HandleFunc("/audit/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		events, err := stateStore.ListAuditEvents(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(events)
	})

	mux.HandleFunc("/audit/events/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		eventID := strings.TrimPrefix(r.URL.Path, "/audit/events/")
		event, err := stateStore.GetAuditEvent(r.Context(), eventID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(event)
	})
}

func registerPackageRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
	mux.HandleFunc("/packages", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			pkgs, err := stateStore.ListPackages(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(pkgs)

		case http.MethodPost:
			var pkg contractspkg.PackageRecord
			if err := json.NewDecoder(r.Body).Decode(&pkg); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if pkg.Name == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			now := time.Now().UTC()
			if pkg.CreatedAt.IsZero() {
				pkg.CreatedAt = now
			}
			if pkg.UpdatedAt.IsZero() {
				pkg.UpdatedAt = now
			}
			if err := stateStore.SavePackage(r.Context(), pkg); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(pkg)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/packages/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/packages/")

		if r.Method == http.MethodGet && !strings.Contains(path, "/versions") {
			if path == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			pkg, err := stateStore.GetPackage(r.Context(), path)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(pkg)
			return
		}

		if strings.HasSuffix(path, "/versions") || strings.Contains(path, "/versions/") {
			name := strings.TrimSuffix(path, "/versions")
			if r.Method == http.MethodGet {
				vers, err := stateStore.ListPackageVersions(r.Context(), name)
				if err != nil {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(vers)
				return
			}
			if r.Method == http.MethodPost {
				var pv contractspkg.PackageVersion
				if err := json.NewDecoder(r.Body).Decode(&pv); err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if pv.CreatedAt.IsZero() {
					pv.CreatedAt = time.Now().UTC()
				}
				if err := stateStore.SavePackageVersion(r.Context(), pv); err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(pv)
				return
			}
		}

		w.WriteHeader(http.StatusMethodNotAllowed)
	})
}

// registerDashboard registers the embedded dev dashboard at /dashboard.
// This is a DEVELOMENT-ONLY convenience — NOT the production Control Plane.
// Gate behind ECD_DEV_DASHBOARD=true to prevent accidental use in production.
func registerDashboard(mux *http.ServeMux) {
	mux.HandleFunc("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		data, err := dashboardFS.ReadFile("dashboard.html")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})
}

func registerMetaMemberRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
	mux.HandleFunc("/meta-members", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		type memberStatus struct {
			Role   string         `json:"role"`
			Config map[string]any `json:"config,omitempty"`
			Legacy bool           `json:"legacy,omitempty"`
		}
		primaryRoles := []struct {
			role   string
			legacy bool
		}{
			{"watchdog", false},
			{"curator", true},
			{"architect", true},
		}
		var result []memberStatus
		for _, pr := range primaryRoles {
			config, _ := stateStore.GetMetaMemberConfig(r.Context(), pr.role)
			result = append(result, memberStatus{Role: pr.role, Config: config, Legacy: pr.legacy})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	mux.HandleFunc("/meta-members/", func(w http.ResponseWriter, r *http.Request) {
		remainder := strings.TrimPrefix(r.URL.Path, "/meta-members/")
		parts := strings.SplitN(remainder, "/", 2)
		if len(parts) != 2 || parts[1] != "config" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		role := parts[0]
		if !contractsmeta.IsValidRole(role) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodGet {
			config, err := stateStore.GetMetaMemberConfig(r.Context(), role)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(config)
			return
		}
		if r.Method == http.MethodPut {
			var config map[string]any
			if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err := stateStore.SaveMetaMemberConfig(r.Context(), role, config); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
}

func registerWorkflowRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
	engine := internalworkflow.NewEngine(stateStore)

	mux.HandleFunc("/workflows", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var tpl contractswf.WorkflowTemplate
			if err := json.NewDecoder(r.Body).Decode(&tpl); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if tpl.Name == "" || tpl.Version == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			tpl.ID = fmt.Sprintf("wf-%d", time.Now().UnixNano())
			if tpl.CreatedBy == "" {
				tpl.CreatedBy = "human"
			}
			if tpl.Status == "" {
				tpl.Status = contractswf.TemplateStatusDraft
			}
			if err := engine.CreateTemplate(r.Context(), tpl); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(tpl)
			return
		}
		if r.Method == http.MethodGet {
			status := r.URL.Query().Get("status")
			templates, err := engine.ListTemplates(r.Context(), status)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(templates)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/workflows/", func(w http.ResponseWriter, r *http.Request) {
		remainder := strings.TrimPrefix(r.URL.Path, "/workflows/")

		// POST /workflows/{id}/activate
		if strings.HasSuffix(remainder, "/activate") {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			id := strings.TrimSuffix(remainder, "/activate")
			if err := engine.ActivateTemplate(r.Context(), id); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
				now := time.Now().UTC()
				_ = stateStore.SaveGovernanceRecord(r.Context(), contractsgovernance.GovernanceRecord{
					RecordID:   fmt.Sprintf("gov-wf-%d", now.UnixNano()),
					Action:     "workflow_activate",
					TargetType: "workflow_template",
					TargetID:   id,
					Actor:      "architect",
					Status:     "approved",
					Reason:     "workflow template activated",
					ProposedAt: now,
					ApprovedAt: &now,
					ApprovedBy: "architect",
				})
				_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
					EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
					EventType:  "workflow_activated",
					Actor:      "architect",
					TargetType: "workflow_template",
					TargetID:   id,
					Timestamp:  now,
				})
		tpl, _ := engine.GetTemplate(r.Context(), id)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(tpl)
			return
		}

		// POST /workflows/{id}/deprecate
		if strings.HasSuffix(remainder, "/deprecate") {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			id := strings.TrimSuffix(remainder, "/deprecate")
			if err := engine.DeprecateTemplate(r.Context(), id); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			tpl, _ := engine.GetTemplate(r.Context(), id)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(tpl)
			return
		}

		// /workflows/{id}/instantiate
		if strings.HasSuffix(remainder, "/instantiate") {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			id := strings.TrimSuffix(remainder, "/instantiate")
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil && err != io.EOF {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			inst, err := engine.Instantiate(r.Context(), id, input)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(inst)
			return
		}

		// /workflows/instances/{id}
		if strings.HasPrefix(remainder, "instances/") {
			instID := strings.TrimPrefix(remainder, "instances/")
			if r.Method == http.MethodGet {
				inst, err := engine.GetInstance(r.Context(), instID)
				if err != nil {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(inst)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// /workflows/instances (list)
		if remainder == "instances" {
			if r.Method == http.MethodGet {
				instances, err := engine.ListInstances(r.Context())
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(instances)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// /workflows/{id} — GET single template or PUT update
		if r.Method == http.MethodGet {
			tpl, err := engine.GetTemplate(r.Context(), remainder)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(tpl)
			return
		}
		if r.Method == http.MethodPut {
			var tpl contractswf.WorkflowTemplate
			if err := json.NewDecoder(r.Body).Decode(&tpl); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			tpl.ID = remainder
			// Validate status transition if status is being changed
			existing, err := engine.GetTemplate(r.Context(), remainder)
			if err == nil && tpl.Status != "" && tpl.Status != existing.Status {
				if !existing.Status.CanTransitionTo(tpl.Status) {
					w.WriteHeader(http.StatusConflict)
					_, _ = w.Write([]byte(fmt.Sprintf("cannot transition from %s to %s", existing.Status, tpl.Status)))
					return
				}
			}
			if err := engine.CreateTemplate(r.Context(), tpl); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(tpl)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
}

func registerAdmissionRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
	svc := internaladmission.NewService(stateStore)

	mux.HandleFunc("/admissions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var report contractsadmission.AdmissionReport
			if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if report.AgentName == "" || report.Source == "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte("agent_name and source are required"))
				return
			}
			report.ID = fmt.Sprintf("adm-%d", time.Now().UnixNano())
			if err := svc.Submit(r.Context(), report); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(report)
			return
		}
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		reports, err := svc.ListReports(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(reports)
	})

	mux.HandleFunc("/admissions/", func(w http.ResponseWriter, r *http.Request) {
		remainder := strings.TrimPrefix(r.URL.Path, "/admissions/")
		parts := strings.SplitN(remainder, "/", 2)
		id := parts[0]

		// /admissions/{id}/approve
		if len(parts) == 2 && parts[1] == "approve" {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			var body struct{ Reviewer string `json:"reviewer"` }
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body.Reviewer == "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte("reviewer is required"))
				return
			}
			if err := svc.Approve(r.Context(), id, body.Reviewer); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
				EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
				EventType:  "admission_approved",
				Actor:      body.Reviewer,
				TargetType: "admission",
				TargetID:   id,
				Timestamp:  time.Now(),
				Payload:    map[string]any{"status": "approved"},
			})
			report, _ := svc.GetReport(r.Context(), id)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(report)
			return
		}

		// /admissions/{id}/reject
		if len(parts) == 2 && parts[1] == "reject" {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			var body struct{ Reviewer string `json:"reviewer"` }
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body.Reviewer == "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte("reviewer is required"))
				return
			}
			if err := svc.Reject(r.Context(), id, body.Reviewer); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			_ = stateStore.SaveAuditEvent(r.Context(), contractsaudit.AuditEvent{
				EventID:    fmt.Sprintf("audit-%d", time.Now().UnixNano()),
				EventType:  "admission_rejected",
				Actor:      body.Reviewer,
				TargetType: "admission",
				TargetID:   id,
				Timestamp:  time.Now(),
				Payload:    map[string]any{"status": "rejected"},
			})
			report, _ := svc.GetReport(r.Context(), id)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(report)
			return
		}

		// /admissions/{id} -- GET single report
		if r.Method == http.MethodGet && len(parts) == 1 {
			report, err := svc.GetReport(r.Context(), id)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(report)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
}

// isTerminalState returns true if the task state is a final state that
// cannot transition further (completed, failed, or cancelled).
func isTerminalState(state string) bool {
	return state == "completed" || state == "failed" || state == "cancelled"
}

// RegisterAgentAwareRoutes adds the /nodes/agents endpoint that returns
// agent information grouped by node, sourced from adapter descriptors.
func RegisterAgentAwareRoutes(mux *http.ServeMux, adapters map[string]internaladapters.Adapter) {
	mux.HandleFunc("/nodes/agents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		type agentView struct {
			AgentID         string   `json:"agent_id"`
			DisplayName     string   `json:"display_name"`
			Description     string   `json:"description,omitempty"`
			DepartmentScope []string `json:"department_scope,omitempty"`
			Capabilities    []string `json:"capabilities,omitempty"`
			Targetable      bool     `json:"targetable"`
		}
		type nodeAgentsView struct {
			NodeID string      `json:"node_id"`
			Agents []agentView `json:"agents"`
		}
		var result []nodeAgentsView
		for nodeID, adapter := range adapters {
			descriptor, err := adapter.DescribeNode(r.Context())
			if err != nil {
				continue
			}
			if len(descriptor.Agents) == 0 {
				continue
			}
			agents := make([]agentView, len(descriptor.Agents))
			for i, a := range descriptor.Agents {
				agents[i] = agentView{
					AgentID:         a.AgentID,
					DisplayName:     a.DisplayName,
					Description:     a.Description,
					DepartmentScope: a.DepartmentScope,
					Capabilities:    a.Capabilities,
					Targetable:      a.Targetable,
				}
			}
			result = append(result, nodeAgentsView{
				NodeID: nodeID,
				Agents: agents,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
}

// RegisterDiscoveryBackedAgentRoutes adds the /nodes/agents/discovery endpoint
// that returns agent candidates sourced from persisted node agent catalogs.
// Supports ?department= and ?company= query parameters for filtering.
func RegisterDiscoveryBackedAgentRoutes(mux *http.ServeMux, svc discovery.Service) {
	mux.HandleFunc("/nodes/agents/discovery", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		companyID := r.URL.Query().Get("company")
		if companyID == "" {
			companyID = "local-dev"
		}
		departmentID := r.URL.Query().Get("department")
		candidates, err := svc.FindAgentCandidates(r.Context(), companyID, departmentID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		type candidateView struct {
			NodeID          string   `json:"node_id"`
			AgentID         string   `json:"agent_id"`
			DepartmentScope []string `json:"department_scope,omitempty"`
			Targetable      bool     `json:"targetable"`
			CatalogStale    bool     `json:"catalog_stale"`
		}
		result := make([]candidateView, len(candidates))
		for i, c := range candidates {
			result[i] = candidateView{
				NodeID:          c.NodeID,
				AgentID:         c.AgentID,
				DepartmentScope: c.DepartmentScope,
				Targetable:      c.Targetable,
				CatalogStale:    c.CatalogStale,
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
}
