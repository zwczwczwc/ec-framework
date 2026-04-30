package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"

	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractspkg "ec-framework/ec_framework/runtime_go/contracts/pkg"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
)

var errNotFound = errors.New("not found")

type MemoryStateStore struct {
	mu               sync.RWMutex
	nodes            map[string]contractsnode.NodeRecord
	tasks            map[string]contractsruntime.RuntimeTask
	handoffs         map[string]contractshandoff.HandoffRecord
	events           map[string][]contractsruntime.TaskEvent
	installs         map[string]contractsinstall.InstallRecord
	governance       map[string]contractsgovernance.GovernanceRecord
	auditEvents      map[string]contractsaudit.AuditEvent
	packages            map[string]contractspkg.PackageRecord
	packageVersions     map[string]contractspkg.PackageVersion
	metaMemberConfigs   map[string]map[string]any
	workflowTemplates   map[string]contractswf.WorkflowTemplate
	workflowInstances   map[string]contractswf.WorkflowInstance
	admissionReports    map[string]contractsadmission.AdmissionReport
	agentCatalogs       map[string]agentCatalogEntry
}

type agentCatalogEntry struct {
	Version string
	Agents  []contractsnode.AgentAdvertisement
}

func NewMemoryStateStore() *MemoryStateStore {
	return &MemoryStateStore{
		nodes:            map[string]contractsnode.NodeRecord{},
		tasks:            map[string]contractsruntime.RuntimeTask{},
		handoffs:         map[string]contractshandoff.HandoffRecord{},
		events:           map[string][]contractsruntime.TaskEvent{},
		installs:         map[string]contractsinstall.InstallRecord{},
		governance:       map[string]contractsgovernance.GovernanceRecord{},
		auditEvents:      map[string]contractsaudit.AuditEvent{},
		packages:          map[string]contractspkg.PackageRecord{},
		packageVersions:   map[string]contractspkg.PackageVersion{},
		metaMemberConfigs: make(map[string]map[string]any),
		workflowTemplates: map[string]contractswf.WorkflowTemplate{},
		workflowInstances: map[string]contractswf.WorkflowInstance{},
		admissionReports:  map[string]contractsadmission.AdmissionReport{},
		agentCatalogs:     map[string]agentCatalogEntry{},
	}
}

func (s *MemoryStateStore) SaveNode(_ context.Context, node contractsnode.NodeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nodes[node.NodeID] = node
	return nil
}

func (s *MemoryStateStore) GetNode(_ context.Context, nodeID string) (contractsnode.NodeRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	node, ok := s.nodes[nodeID]
	if !ok {
		return contractsnode.NodeRecord{}, errNotFound
	}
	return node, nil
}

func (s *MemoryStateStore) ListNodes(context.Context) ([]contractsnode.NodeRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.nodes))
	for id := range s.nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	nodes := make([]contractsnode.NodeRecord, 0, len(ids))
	for _, id := range ids {
		nodes = append(nodes, s.nodes[id])
	}
	return nodes, nil
}

func (s *MemoryStateStore) ListNodesFiltered(ctx context.Context, lifecycleState string, healthState string) ([]contractsnode.NodeRecord, error) {
	all, err := s.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	var filtered []contractsnode.NodeRecord
	for _, n := range all {
		if lifecycleState != "" && n.LifecycleState != lifecycleState {
			continue
		}
		if healthState != "" && n.HealthState != healthState {
			continue
		}
		filtered = append(filtered, n)
	}
	return filtered, nil
}

func (s *MemoryStateStore) DeleteNode(_ context.Context, nodeID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.nodes, nodeID)
	return nil
}

func (s *MemoryStateStore) SaveTask(_ context.Context, task contractsruntime.RuntimeTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.TaskID] = task
	return nil
}

func (s *MemoryStateStore) GetTask(_ context.Context, taskID string) (contractsruntime.RuntimeTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[taskID]
	if !ok {
		return contractsruntime.RuntimeTask{}, errNotFound
	}
	return task, nil
}

func (s *MemoryStateStore) ListTasks(context.Context) ([]contractsruntime.RuntimeTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.tasks))
	for id := range s.tasks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	tasks := make([]contractsruntime.RuntimeTask, 0, len(ids))
	for _, id := range ids {
		tasks = append(tasks, s.tasks[id])
	}
	return tasks, nil
}

func (s *MemoryStateStore) ListTasksFiltered(ctx context.Context, state string, limit int, offset int) ([]contractsruntime.RuntimeTask, error) {
	all, err := s.ListTasks(ctx)
	if err != nil {
		return nil, err
	}
	var filtered []contractsruntime.RuntimeTask
	for _, t := range all {
		if state != "" && t.CurrentState != state {
			continue
		}
		filtered = append(filtered, t)
	}
	if offset > 0 {
		if offset >= len(filtered) {
			return []contractsruntime.RuntimeTask{}, nil
		}
		filtered = filtered[offset:]
	}
	if limit > 0 && limit < len(filtered) {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

func (s *MemoryStateStore) SaveHandoff(_ context.Context, handoff contractshandoff.HandoffRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handoffs[handoff.HandoffID] = handoff
	return nil
}

func (s *MemoryStateStore) GetHandoff(_ context.Context, handoffID string) (contractshandoff.HandoffRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	handoff, ok := s.handoffs[handoffID]
	if !ok {
		return contractshandoff.HandoffRecord{}, errNotFound
	}
	return handoff, nil
}

func (s *MemoryStateStore) ListHandoffsForTask(_ context.Context, taskID string) ([]contractshandoff.HandoffRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var results []contractshandoff.HandoffRecord
	for _, h := range s.handoffs {
		if h.ParentTaskID == taskID {
			results = append(results, h)
		}
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.Before(results[j].CreatedAt)
	})
	return results, nil
}

func (s *MemoryStateStore) ListAllHandoffs(context.Context) ([]contractshandoff.HandoffRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.handoffs))
	for id := range s.handoffs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	results := make([]contractshandoff.HandoffRecord, 0, len(ids))
	for _, id := range ids {
		results = append(results, s.handoffs[id])
	}
	return results, nil
}

func (s *MemoryStateStore) AppendEvent(_ context.Context, event contractsruntime.TaskEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[event.TaskID] = append(s.events[event.TaskID], event)
	return nil
}

func (s *MemoryStateStore) QueryEvents(_ context.Context, taskID string) ([]contractsruntime.TaskEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	events := s.events[taskID]
	copied := make([]contractsruntime.TaskEvent, len(events))
	copy(copied, events)
	return copied, nil
}

func (s *MemoryStateStore) SaveInstallRecord(_ context.Context, record contractsinstall.InstallRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.installs[record.InstallID] = record
	return nil
}

func (s *MemoryStateStore) GetInstallRecord(_ context.Context, installID string) (contractsinstall.InstallRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.installs[installID]
	if !ok {
		return contractsinstall.InstallRecord{}, errNotFound
	}
	return record, nil
}

func (s *MemoryStateStore) ListInstallRecords(context.Context) ([]contractsinstall.InstallRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.installs))
	for id := range s.installs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	records := make([]contractsinstall.InstallRecord, 0, len(ids))
	for _, id := range ids {
		records = append(records, s.installs[id])
	}
	return records, nil
}

func (s *MemoryStateStore) ListInstallRecordsFiltered(ctx context.Context, state string, nodeID string, limit int, offset int) ([]contractsinstall.InstallRecord, error) {
	all, err := s.ListInstallRecords(ctx)
	if err != nil {
		return nil, err
	}
	var filtered []contractsinstall.InstallRecord
	for _, r := range all {
		if state != "" && r.ExecutionState != state {
			continue
		}
		if nodeID != "" && r.TargetNodeID != nodeID {
			continue
		}
		filtered = append(filtered, r)
	}
	if offset > 0 {
		if offset >= len(filtered) {
			return []contractsinstall.InstallRecord{}, nil
		}
		filtered = filtered[offset:]
	}
	if limit > 0 && limit < len(filtered) {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

func (s *MemoryStateStore) SaveGovernanceRecord(_ context.Context, record contractsgovernance.GovernanceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.governance[record.RecordID] = record
	return nil
}

func (s *MemoryStateStore) GetGovernanceRecord(_ context.Context, recordID string) (contractsgovernance.GovernanceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.governance[recordID]
	if !ok {
		return contractsgovernance.GovernanceRecord{}, errNotFound
	}
	return record, nil
}

func (s *MemoryStateStore) ListGovernanceRecords(context.Context) ([]contractsgovernance.GovernanceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.governance))
	for id := range s.governance {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	records := make([]contractsgovernance.GovernanceRecord, 0, len(ids))
	for _, id := range ids {
		records = append(records, s.governance[id])
	}
	return records, nil
}

func (s *MemoryStateStore) ListGovernanceRecordsFiltered(_ context.Context, action string, status string) ([]contractsgovernance.GovernanceRecord, error) {
	all, err := s.ListGovernanceRecords(context.Background())
	if err != nil {
		return nil, err
	}
	var filtered []contractsgovernance.GovernanceRecord
	for _, r := range all {
		if action != "" && string(r.Action) != action {
			continue
		}
		if status != "" && r.Status != status {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered, nil
}

func (s *MemoryStateStore) SaveAuditEvent(_ context.Context, event contractsaudit.AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditEvents[event.EventID] = event
	return nil
}

func (s *MemoryStateStore) GetAuditEvent(_ context.Context, eventID string) (contractsaudit.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	event, ok := s.auditEvents[eventID]
	if !ok {
		return contractsaudit.AuditEvent{}, errNotFound
	}
	return event, nil
}

func (s *MemoryStateStore) ListAuditEvents(context.Context) ([]contractsaudit.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.auditEvents))
	for id := range s.auditEvents {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	events := make([]contractsaudit.AuditEvent, 0, len(ids))
	for _, id := range ids {
		events = append(events, s.auditEvents[id])
	}
	return events, nil
}

func (s *MemoryStateStore) SavePackage(_ context.Context, pkg contractspkg.PackageRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packages[pkg.Name] = pkg
	return nil
}

func (s *MemoryStateStore) GetPackage(_ context.Context, name string) (contractspkg.PackageRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pkg, ok := s.packages[name]
	if !ok {
		return contractspkg.PackageRecord{}, errNotFound
	}
	return pkg, nil
}

func (s *MemoryStateStore) ListPackages(context.Context) ([]contractspkg.PackageRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.packages))
	for id := range s.packages {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	pkgs := make([]contractspkg.PackageRecord, 0, len(ids))
	for _, id := range ids {
		pkgs = append(pkgs, s.packages[id])
	}
	return pkgs, nil
}

func (s *MemoryStateStore) SavePackageVersion(_ context.Context, pv contractspkg.PackageVersion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packageVersions[pv.Name+"/"+pv.Version] = pv
	return nil
}

func (s *MemoryStateStore) GetPackageVersion(_ context.Context, name string, version string) (contractspkg.PackageVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pv, ok := s.packageVersions[name+"/"+version]
	if !ok {
		return contractspkg.PackageVersion{}, errNotFound
	}
	return pv, nil
}

func (s *MemoryStateStore) ListPackageVersions(_ context.Context, name string) ([]contractspkg.PackageVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var results []contractspkg.PackageVersion
	for _, pv := range s.packageVersions {
		if pv.Name == name {
			results = append(results, pv)
		}
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.Before(results[j].CreatedAt)
	})
	return results, nil
}

func (s *MemoryStateStore) SaveMetaMemberConfig(_ context.Context, role string, config map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := make(map[string]any, len(config))
	for k, v := range config {
		copied[k] = v
	}
	s.metaMemberConfigs[role] = copied
	return nil
}

func (s *MemoryStateStore) GetMetaMemberConfig(_ context.Context, role string) (map[string]any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	config, ok := s.metaMemberConfigs[role]
	if !ok {
		return nil, fmt.Errorf("config for role %s not found", role)
	}
	copied := make(map[string]any, len(config))
	for k, v := range config {
		copied[k] = v
	}
	return copied, nil
}

func (s *MemoryStateStore) SaveWorkflowTemplate(_ context.Context, tpl contractswf.WorkflowTemplate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workflowTemplates[tpl.ID] = tpl
	return nil
}

func (s *MemoryStateStore) GetWorkflowTemplate(_ context.Context, id string) (contractswf.WorkflowTemplate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tpl, ok := s.workflowTemplates[id]
	if !ok {
		return contractswf.WorkflowTemplate{}, errNotFound
	}
	return tpl, nil
}

func (s *MemoryStateStore) ListWorkflowTemplates(context.Context) ([]contractswf.WorkflowTemplate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.workflowTemplates))
	for id := range s.workflowTemplates {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	templates := make([]contractswf.WorkflowTemplate, 0, len(ids))
	for _, id := range ids {
		templates = append(templates, s.workflowTemplates[id])
	}
	return templates, nil
}

func (s *MemoryStateStore) ListWorkflowTemplatesFiltered(ctx context.Context, status string) ([]contractswf.WorkflowTemplate, error) {
	all, err := s.ListWorkflowTemplates(ctx)
	if err != nil {
		return nil, err
	}
	var filtered []contractswf.WorkflowTemplate
	for _, t := range all {
		if status != "" && string(t.Status) != status {
			continue
		}
		filtered = append(filtered, t)
	}
	return filtered, nil
}

func (s *MemoryStateStore) SaveWorkflowInstance(_ context.Context, inst contractswf.WorkflowInstance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workflowInstances[inst.ID] = inst
	return nil
}

func (s *MemoryStateStore) GetWorkflowInstance(_ context.Context, id string) (contractswf.WorkflowInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inst, ok := s.workflowInstances[id]
	if !ok {
		return contractswf.WorkflowInstance{}, errNotFound
	}
	return inst, nil
}

func (s *MemoryStateStore) ListWorkflowInstances(context.Context) ([]contractswf.WorkflowInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.workflowInstances))
	for id := range s.workflowInstances {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	instances := make([]contractswf.WorkflowInstance, 0, len(ids))
	for _, id := range ids {
		instances = append(instances, s.workflowInstances[id])
	}
	return instances, nil
}

func (s *MemoryStateStore) SaveNodeAgentCatalog(_ context.Context, nodeID string, version string, agents []contractsnode.AgentAdvertisement) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := make([]contractsnode.AgentAdvertisement, len(agents))
	copy(copied, agents)
	s.agentCatalogs[nodeID] = agentCatalogEntry{Version: version, Agents: copied}
	return nil
}

func (s *MemoryStateStore) GetNodeAgentCatalog(_ context.Context, nodeID string) (string, []contractsnode.AgentAdvertisement, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.agentCatalogs[nodeID]
	if !ok {
		return "", nil, errNotFound
	}
	copied := make([]contractsnode.AgentAdvertisement, len(entry.Agents))
	copy(copied, entry.Agents)
	return entry.Version, copied, nil
}

func (s *MemoryStateStore) SaveAdmissionReport(_ context.Context, report contractsadmission.AdmissionReport) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.admissionReports[report.ID] = report
	return nil
}

func (s *MemoryStateStore) GetAdmissionReport(_ context.Context, id string) (contractsadmission.AdmissionReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	report, ok := s.admissionReports[id]
	if !ok {
		return contractsadmission.AdmissionReport{}, errNotFound
	}
	return report, nil
}

func (s *MemoryStateStore) ListAdmissionReports(context.Context) ([]contractsadmission.AdmissionReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.admissionReports))
	for id := range s.admissionReports {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	reports := make([]contractsadmission.AdmissionReport, 0, len(ids))
	for _, id := range ids {
		reports = append(reports, s.admissionReports[id])
	}
	return reports, nil
}
