package store

import (
	"context"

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

type StateStore interface {
	SaveNode(ctx context.Context, node contractsnode.NodeRecord) error
	GetNode(ctx context.Context, nodeID string) (contractsnode.NodeRecord, error)
	ListNodes(ctx context.Context) ([]contractsnode.NodeRecord, error)
	ListNodesFiltered(ctx context.Context, lifecycleState string, healthState string) ([]contractsnode.NodeRecord, error)
	DeleteNode(ctx context.Context, nodeID string) error
	SaveTask(ctx context.Context, task contractsruntime.RuntimeTask) error
	GetTask(ctx context.Context, taskID string) (contractsruntime.RuntimeTask, error)
	ListTasks(ctx context.Context) ([]contractsruntime.RuntimeTask, error)
	ListTasksFiltered(ctx context.Context, state string, limit int, offset int) ([]contractsruntime.RuntimeTask, error)
	SaveHandoff(ctx context.Context, handoff contractshandoff.HandoffRecord) error
	GetHandoff(ctx context.Context, handoffID string) (contractshandoff.HandoffRecord, error)
	ListHandoffsForTask(ctx context.Context, taskID string) ([]contractshandoff.HandoffRecord, error)
	ListAllHandoffs(ctx context.Context) ([]contractshandoff.HandoffRecord, error)
	AppendEvent(ctx context.Context, event contractsruntime.TaskEvent) error
	QueryEvents(ctx context.Context, taskID string) ([]contractsruntime.TaskEvent, error)
	SaveInstallRecord(ctx context.Context, record contractsinstall.InstallRecord) error
	GetInstallRecord(ctx context.Context, installID string) (contractsinstall.InstallRecord, error)
	ListInstallRecords(ctx context.Context) ([]contractsinstall.InstallRecord, error)
	ListInstallRecordsFiltered(ctx context.Context, state string, nodeID string, limit int, offset int) ([]contractsinstall.InstallRecord, error)
	SaveGovernanceRecord(ctx context.Context, record contractsgovernance.GovernanceRecord) error
	GetGovernanceRecord(ctx context.Context, recordID string) (contractsgovernance.GovernanceRecord, error)
	ListGovernanceRecords(ctx context.Context) ([]contractsgovernance.GovernanceRecord, error)
	ListGovernanceRecordsFiltered(ctx context.Context, action string, status string) ([]contractsgovernance.GovernanceRecord, error)
	SaveAuditEvent(ctx context.Context, event contractsaudit.AuditEvent) error
	GetAuditEvent(ctx context.Context, eventID string) (contractsaudit.AuditEvent, error)
	ListAuditEvents(ctx context.Context) ([]contractsaudit.AuditEvent, error)
	SavePackage(ctx context.Context, pkg contractspkg.PackageRecord) error
	GetPackage(ctx context.Context, name string) (contractspkg.PackageRecord, error)
	ListPackages(ctx context.Context) ([]contractspkg.PackageRecord, error)
	SavePackageVersion(ctx context.Context, pv contractspkg.PackageVersion) error
	GetPackageVersion(ctx context.Context, name string, version string) (contractspkg.PackageVersion, error)
	ListPackageVersions(ctx context.Context, name string) ([]contractspkg.PackageVersion, error)

	// Meta-member config operations
	SaveMetaMemberConfig(ctx context.Context, role string, config map[string]any) error
	GetMetaMemberConfig(ctx context.Context, role string) (map[string]any, error)

	// Workflow template operations
	SaveWorkflowTemplate(ctx context.Context, tpl contractswf.WorkflowTemplate) error
	GetWorkflowTemplate(ctx context.Context, id string) (contractswf.WorkflowTemplate, error)
	ListWorkflowTemplates(ctx context.Context) ([]contractswf.WorkflowTemplate, error)
	ListWorkflowTemplatesFiltered(ctx context.Context, status string) ([]contractswf.WorkflowTemplate, error)

	// Workflow instance operations
	SaveWorkflowInstance(ctx context.Context, inst contractswf.WorkflowInstance) error
	GetWorkflowInstance(ctx context.Context, id string) (contractswf.WorkflowInstance, error)
	ListWorkflowInstances(ctx context.Context) ([]contractswf.WorkflowInstance, error)

	// Admission report operations
	SaveAdmissionReport(ctx context.Context, report contractsadmission.AdmissionReport) error
	GetAdmissionReport(ctx context.Context, id string) (contractsadmission.AdmissionReport, error)
	ListAdmissionReports(ctx context.Context) ([]contractsadmission.AdmissionReport, error)

	// Agent catalog operations
	SaveNodeAgentCatalog(ctx context.Context, nodeID string, version string, agents []contractsnode.AgentAdvertisement) error
	GetNodeAgentCatalog(ctx context.Context, nodeID string) (string, []contractsnode.AgentAdvertisement, error)
}
