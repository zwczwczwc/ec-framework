CREATE TABLE IF NOT EXISTS nodes (
  node_id TEXT PRIMARY KEY,
  company_id TEXT NOT NULL,
  node_kind TEXT NOT NULL,
  adapter_type TEXT NOT NULL,
  display_name TEXT NOT NULL,
  capability_profile JSONB NOT NULL,
  lifecycle_state TEXT NOT NULL,
  health_state TEXT NOT NULL,
  last_heartbeat_at TIMESTAMPTZ,
  last_seen_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_nodes_company_lifecycle ON nodes(company_id, lifecycle_state);

CREATE TABLE IF NOT EXISTS tasks (
  task_id TEXT PRIMARY KEY,
  trace_id TEXT NOT NULL,
  company_id TEXT NOT NULL,
  origin_request_id TEXT NOT NULL,
  task_type TEXT NOT NULL,
  task_context JSONB NOT NULL,
  constraints JSONB,
  current_state TEXT NOT NULL,
  owner_node_id TEXT,
  main_agent_binding TEXT,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_trace ON tasks(trace_id);
CREATE INDEX IF NOT EXISTS idx_tasks_company_state ON tasks(company_id, current_state);

CREATE TABLE IF NOT EXISTS handoffs (
  handoff_id TEXT PRIMARY KEY,
  parent_task_id TEXT NOT NULL,
  child_task_id TEXT,
  source_node_id TEXT NOT NULL,
  target_node_id TEXT NOT NULL,
  handoff_package JSONB NOT NULL,
  handoff_state TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  completed_at TIMESTAMPTZ,
  result_summary TEXT
);

CREATE INDEX IF NOT EXISTS idx_handoffs_parent_task ON handoffs(parent_task_id);

CREATE TABLE IF NOT EXISTS task_events (
  event_id TEXT PRIMARY KEY,
  trace_id TEXT NOT NULL,
  task_id TEXT NOT NULL,
  handoff_id TEXT,
  node_id TEXT,
  event_type TEXT NOT NULL,
  event_time TIMESTAMPTZ NOT NULL,
  payload JSONB NOT NULL,
  actor TEXT
);

CREATE INDEX IF NOT EXISTS idx_task_events_task ON task_events(task_id);
CREATE INDEX IF NOT EXISTS idx_task_events_trace ON task_events(trace_id);

CREATE TABLE IF NOT EXISTS governance_events (
  event_id TEXT PRIMARY KEY,
  event_type TEXT NOT NULL,
  trace_id TEXT,
  task_id TEXT,
  node_id TEXT,
  install_id TEXT,
  proposal_ref TEXT,
  approval_ref TEXT,
  event_time TIMESTAMPTZ NOT NULL,
  payload JSONB NOT NULL,
  actor TEXT
);

CREATE INDEX IF NOT EXISTS idx_governance_events_trace ON governance_events(trace_id);

CREATE TABLE IF NOT EXISTS install_records (
  install_id TEXT PRIMARY KEY,
  package_ref TEXT NOT NULL,
  target_node_id TEXT NOT NULL,
  execution_state TEXT NOT NULL,
  manifest_checksum TEXT,
  install_steps JSONB,
  install_result JSONB,
  rollback_result JSONB,
  created_at TIMESTAMPTZ NOT NULL,
  completed_at TIMESTAMPTZ,
  rollback_record_id TEXT
);

CREATE TABLE IF NOT EXISTS governance_records (
  record_id TEXT PRIMARY KEY,
  action TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  actor TEXT NOT NULL,
  status TEXT NOT NULL,
  reason TEXT,
  proposed_at TIMESTAMPTZ NOT NULL,
  approved_at TIMESTAMPTZ,
  approved_by TEXT,
  executed_at TIMESTAMPTZ,
  result TEXT
);

CREATE INDEX IF NOT EXISTS idx_governance_records_target ON governance_records(target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_governance_records_action ON governance_records(action);

CREATE TABLE IF NOT EXISTS audit_events (
  event_id TEXT PRIMARY KEY,
  event_type TEXT NOT NULL,
  actor TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  event_time TIMESTAMPTZ NOT NULL,
  payload JSONB
);

CREATE INDEX IF NOT EXISTS idx_audit_events_target ON audit_events(target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_time ON audit_events(event_time);

CREATE TABLE IF NOT EXISTS packages (
  name TEXT PRIMARY KEY,
  latest_version TEXT,
  description TEXT,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS package_versions (
  name TEXT NOT NULL,
  version TEXT NOT NULL,
  checksum TEXT,
  manifest JSONB NOT NULL,
  compatible BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (name, version)
);

CREATE TABLE IF NOT EXISTS meta_member_configs (
    role VARCHAR(32) PRIMARY KEY,
    config JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS workflow_templates (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    version VARCHAR(32) NOT NULL,
    description TEXT,
    steps JSONB NOT NULL,
    error_handling JSONB,
    created_by VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(name, version)
);

CREATE TABLE IF NOT EXISTS workflow_instances (
    id VARCHAR(64) PRIMARY KEY,
    template_id VARCHAR(64) NOT NULL REFERENCES workflow_templates(id),
    template_version VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'running',
    current_step INT NOT NULL DEFAULT 0,
    step_results JSONB,
    task_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_workflow_instances_template ON workflow_instances(template_id);

CREATE TABLE IF NOT EXISTS node_agent_catalogs (
    node_id TEXT PRIMARY KEY,
    catalog_version TEXT NOT NULL,
    agents_json TEXT NOT NULL,
    advertised_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS admission_reports (
    id VARCHAR(64) PRIMARY KEY,
    agent_name VARCHAR(128) NOT NULL,
    source TEXT NOT NULL,
    compatibility JSONB,
    security JSONB,
    quality JSONB,
    recommendation VARCHAR(32),
    adapter_draft_path TEXT,
    reviewed_by VARCHAR(64),
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
