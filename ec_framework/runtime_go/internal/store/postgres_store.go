package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	contractsaudit "ec-framework/ec_framework/runtime_go/contracts/audit"
	contractsgovernance "ec-framework/ec_framework/runtime_go/contracts/governance"
	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	contractspkg "ec-framework/ec_framework/runtime_go/contracts/pkg"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
)

type PostgresExecDB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type RowScanner interface {
	Scan(dest ...any) error
}

type PostgresQueryDB interface {
	QueryRowContext(ctx context.Context, query string, args ...any) RowScanner
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type PostgresStateStore struct {
	execDB  PostgresExecDB
	queryDB PostgresQueryDB
}

func NewPostgresExecStore(db PostgresExecDB) *PostgresStateStore {
	return &PostgresStateStore{execDB: db}
}

func NewPostgresQueryStore(db PostgresQueryDB) *PostgresStateStore {
	return &PostgresStateStore{queryDB: db}
}

func NewPostgresStateStore(db interface {
	PostgresExecDB
	PostgresQueryDB
}) *PostgresStateStore {
	return &PostgresStateStore{execDB: db, queryDB: db}
}

func (s *PostgresStateStore) SaveNode(ctx context.Context, node contractsnode.NodeRecord) error {
	capJSON, err := json.Marshal(node.CapabilityProfile)
	if err != nil {
		return fmt.Errorf("marshal capability_profile: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO nodes (node_id, company_id, node_kind, adapter_type, display_name, capability_profile, lifecycle_state, health_state, last_heartbeat_at, last_seen_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 ON CONFLICT (node_id) DO UPDATE SET
		   company_id = EXCLUDED.company_id,
		   node_kind = EXCLUDED.node_kind,
		   adapter_type = EXCLUDED.adapter_type,
		   display_name = EXCLUDED.display_name,
		   capability_profile = EXCLUDED.capability_profile,
		   lifecycle_state = EXCLUDED.lifecycle_state,
		   health_state = EXCLUDED.health_state,
		   last_heartbeat_at = EXCLUDED.last_heartbeat_at,
		   last_seen_at = EXCLUDED.last_seen_at`,
		node.NodeID, node.CompanyID, node.NodeKind, node.AdapterType, node.DisplayName,
		capJSON, node.LifecycleState, node.HealthState,
		node.LastHeartbeatAt, node.LastSeenAt,
	)
	return err
}

func (s *PostgresStateStore) GetNode(ctx context.Context, nodeID string) (contractsnode.NodeRecord, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT node_id, company_id, node_kind, adapter_type, display_name, capability_profile, lifecycle_state, health_state, last_heartbeat_at, last_seen_at FROM nodes WHERE node_id = $1`,
		nodeID,
	)
	var node contractsnode.NodeRecord
	var capJSON []byte
	if err := row.Scan(
		&node.NodeID, &node.CompanyID, &node.NodeKind, &node.AdapterType, &node.DisplayName,
		&capJSON, &node.LifecycleState, &node.HealthState,
		&node.LastHeartbeatAt, &node.LastSeenAt,
	); err != nil {
		return contractsnode.NodeRecord{}, err
	}
	if len(capJSON) > 0 {
		if err := json.Unmarshal(capJSON, &node.CapabilityProfile); err != nil {
			return contractsnode.NodeRecord{}, fmt.Errorf("unmarshal capability_profile: %w", err)
		}
	}
	return node, nil
}

func (s *PostgresStateStore) ListNodes(ctx context.Context) ([]contractsnode.NodeRecord, error) {
	rows, err := s.queryDB.QueryContext(ctx, `SELECT node_id, company_id, node_kind, adapter_type, display_name, capability_profile, lifecycle_state, health_state, last_heartbeat_at, last_seen_at FROM nodes ORDER BY node_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []contractsnode.NodeRecord
	for rows.Next() {
		var node contractsnode.NodeRecord
		var capJSON []byte
		if err := rows.Scan(
			&node.NodeID, &node.CompanyID, &node.NodeKind, &node.AdapterType, &node.DisplayName,
			&capJSON, &node.LifecycleState, &node.HealthState,
			&node.LastHeartbeatAt, &node.LastSeenAt,
		); err != nil {
			return nil, err
		}
		if len(capJSON) > 0 {
			if err := json.Unmarshal(capJSON, &node.CapabilityProfile); err != nil {
				return nil, fmt.Errorf("unmarshal capability_profile: %w", err)
			}
		}
		nodes = append(nodes, node)
	}
	return nodes, rows.Err()
}

func (s *PostgresStateStore) ListNodesFiltered(ctx context.Context, lifecycleState string, healthState string) ([]contractsnode.NodeRecord, error) {
	var conditions []string
	var args []any
	argIdx := 1
	if lifecycleState != "" {
		conditions = append(conditions, fmt.Sprintf("lifecycle_state = $%d", argIdx))
		args = append(args, lifecycleState)
		argIdx++
	}
	if healthState != "" {
		conditions = append(conditions, fmt.Sprintf("health_state = $%d", argIdx))
		args = append(args, healthState)
		argIdx++
	}
	query := `SELECT node_id, company_id, node_kind, adapter_type, display_name, capability_profile, lifecycle_state, health_state, last_heartbeat_at, last_seen_at FROM nodes`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY node_id"

	rows, err := s.queryDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []contractsnode.NodeRecord
	for rows.Next() {
		var node contractsnode.NodeRecord
		var capJSON []byte
		if err := rows.Scan(
			&node.NodeID, &node.CompanyID, &node.NodeKind, &node.AdapterType, &node.DisplayName,
			&capJSON, &node.LifecycleState, &node.HealthState,
			&node.LastHeartbeatAt, &node.LastSeenAt,
		); err != nil {
			return nil, err
		}
		if len(capJSON) > 0 {
			if err := json.Unmarshal(capJSON, &node.CapabilityProfile); err != nil {
				return nil, fmt.Errorf("unmarshal capability_profile: %w", err)
			}
		}
		nodes = append(nodes, node)
	}
	return nodes, rows.Err()
}

func (s *PostgresStateStore) DeleteNode(ctx context.Context, nodeID string) error {
	_, err := s.execDB.ExecContext(ctx, `DELETE FROM nodes WHERE node_id = $1`, nodeID)
	return err
}

func (s *PostgresStateStore) SaveTask(ctx context.Context, task contractsruntime.RuntimeTask) error {
	taskContextJSON, err := json.Marshal(task.TaskContext)
	if err != nil {
		return err
	}
	constraintsJSON, err := json.Marshal(task.Constraints)
	if err != nil {
		return err
	}

	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO tasks (task_id, trace_id, company_id, origin_request_id, task_type, task_context, constraints, current_state, owner_node_id, main_agent_binding, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		 ON CONFLICT (task_id) DO UPDATE SET
		   current_state = EXCLUDED.current_state,
		   owner_node_id = EXCLUDED.owner_node_id,
		   main_agent_binding = EXCLUDED.main_agent_binding,
		   updated_at = EXCLUDED.updated_at`,
		task.TaskID, task.TraceID, task.CompanyID, task.OriginRequestID, task.TaskType,
		taskContextJSON, constraintsJSON, task.CurrentState,
		task.OwnerNodeID, task.MainAgentBinding,
		task.CreatedAt, task.UpdatedAt,
	)
	return err
}

func (s *PostgresStateStore) GetTask(ctx context.Context, taskID string) (contractsruntime.RuntimeTask, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT task_id, trace_id, company_id, origin_request_id, task_type, task_context, constraints, current_state, owner_node_id, main_agent_binding, created_at, updated_at FROM tasks WHERE task_id = $1`,
		taskID,
	)

	var task contractsruntime.RuntimeTask
	var taskContextJSON []byte
	var constraintsJSON []byte
	if err := row.Scan(
		&task.TaskID, &task.TraceID, &task.CompanyID, &task.OriginRequestID, &task.TaskType,
		&taskContextJSON, &constraintsJSON,
		&task.CurrentState, &task.OwnerNodeID, &task.MainAgentBinding,
		&task.CreatedAt, &task.UpdatedAt,
	); err != nil {
		return contractsruntime.RuntimeTask{}, err
	}

	if len(taskContextJSON) > 0 {
		if err := json.Unmarshal(taskContextJSON, &task.TaskContext); err != nil {
			return contractsruntime.RuntimeTask{}, fmt.Errorf("unmarshal task_context: %w", err)
		}
	}
	if len(constraintsJSON) > 0 {
		if err := json.Unmarshal(constraintsJSON, &task.Constraints); err != nil {
			return contractsruntime.RuntimeTask{}, fmt.Errorf("unmarshal constraints: %w", err)
		}
	}
	return task, nil
}

func (s *PostgresStateStore) ListTasks(ctx context.Context) ([]contractsruntime.RuntimeTask, error) {
	rows, err := s.queryDB.QueryContext(ctx, `SELECT task_id, trace_id, company_id, origin_request_id, task_type, task_context, constraints, current_state, owner_node_id, main_agent_binding, created_at, updated_at FROM tasks ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []contractsruntime.RuntimeTask
	for rows.Next() {
		var task contractsruntime.RuntimeTask
		var taskContextJSON []byte
		var constraintsJSON []byte
		if err := rows.Scan(
			&task.TaskID, &task.TraceID, &task.CompanyID, &task.OriginRequestID, &task.TaskType,
			&taskContextJSON, &constraintsJSON,
			&task.CurrentState, &task.OwnerNodeID, &task.MainAgentBinding,
			&task.CreatedAt, &task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(taskContextJSON) > 0 {
			if err := json.Unmarshal(taskContextJSON, &task.TaskContext); err != nil {
				return nil, fmt.Errorf("unmarshal task_context: %w", err)
			}
		}
		if len(constraintsJSON) > 0 {
			if err := json.Unmarshal(constraintsJSON, &task.Constraints); err != nil {
				return nil, fmt.Errorf("unmarshal constraints: %w", err)
			}
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *PostgresStateStore) ListTasksFiltered(ctx context.Context, state string, limit int, offset int) ([]contractsruntime.RuntimeTask, error) {
	var conditions []string
	var args []any
	argIdx := 1
	if state != "" {
		conditions = append(conditions, fmt.Sprintf("current_state = $%d", argIdx))
		args = append(args, state)
		argIdx++
	}
	query := `SELECT task_id, trace_id, company_id, origin_request_id, task_type, task_context, constraints, current_state, owner_node_id, main_agent_binding, created_at, updated_at FROM tasks`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at DESC"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, limit)
		argIdx++
	}
	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, offset)
	}

	rows, err := s.queryDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []contractsruntime.RuntimeTask
	for rows.Next() {
		var task contractsruntime.RuntimeTask
		var taskContextJSON []byte
		var constraintsJSON []byte
		if err := rows.Scan(
			&task.TaskID, &task.TraceID, &task.CompanyID, &task.OriginRequestID, &task.TaskType,
			&taskContextJSON, &constraintsJSON,
			&task.CurrentState, &task.OwnerNodeID, &task.MainAgentBinding,
			&task.CreatedAt, &task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(taskContextJSON) > 0 {
			if err := json.Unmarshal(taskContextJSON, &task.TaskContext); err != nil {
				return nil, fmt.Errorf("unmarshal task_context: %w", err)
			}
		}
		if len(constraintsJSON) > 0 {
			if err := json.Unmarshal(constraintsJSON, &task.Constraints); err != nil {
				return nil, fmt.Errorf("unmarshal constraints: %w", err)
			}
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *PostgresStateStore) SaveHandoff(ctx context.Context, handoff contractshandoff.HandoffRecord) error {
	pkgJSON, err := json.Marshal(handoff.HandoffPackage)
	if err != nil {
		return fmt.Errorf("marshal handoff_package: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO handoffs (handoff_id, parent_task_id, child_task_id, source_node_id, target_node_id, handoff_package, handoff_state, created_at, completed_at, result_summary)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 ON CONFLICT (handoff_id) DO UPDATE SET
		   handoff_state = EXCLUDED.handoff_state,
		   child_task_id = EXCLUDED.child_task_id,
		   completed_at = EXCLUDED.completed_at,
		   result_summary = EXCLUDED.result_summary`,
		handoff.HandoffID, handoff.ParentTaskID, handoff.ChildTaskID,
		handoff.SourceNodeID, handoff.TargetNodeID,
		pkgJSON, handoff.HandoffState,
		handoff.CreatedAt, handoff.CompletedAt, handoff.ResultSummary,
	)
	return err
}

func (s *PostgresStateStore) GetHandoff(ctx context.Context, handoffID string) (contractshandoff.HandoffRecord, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT handoff_id, parent_task_id, child_task_id, source_node_id, target_node_id, handoff_package, handoff_state, created_at, completed_at, result_summary FROM handoffs WHERE handoff_id = $1`,
		handoffID,
	)
	var h contractshandoff.HandoffRecord
	var pkgJSON []byte
	if err := row.Scan(
		&h.HandoffID, &h.ParentTaskID, &h.ChildTaskID,
		&h.SourceNodeID, &h.TargetNodeID,
		&pkgJSON, &h.HandoffState,
		&h.CreatedAt, &h.CompletedAt, &h.ResultSummary,
	); err != nil {
		return contractshandoff.HandoffRecord{}, err
	}
	if len(pkgJSON) > 0 {
		if err := json.Unmarshal(pkgJSON, &h.HandoffPackage); err != nil {
			return contractshandoff.HandoffRecord{}, fmt.Errorf("unmarshal handoff_package: %w", err)
		}
	}
	return h, nil
}

func (s *PostgresStateStore) ListHandoffsForTask(ctx context.Context, taskID string) ([]contractshandoff.HandoffRecord, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT handoff_id, parent_task_id, child_task_id, source_node_id, target_node_id, handoff_package, handoff_state, created_at, completed_at, result_summary FROM handoffs WHERE parent_task_id = $1 ORDER BY created_at`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []contractshandoff.HandoffRecord
	for rows.Next() {
		var h contractshandoff.HandoffRecord
		var pkgJSON []byte
		if err := rows.Scan(
			&h.HandoffID, &h.ParentTaskID, &h.ChildTaskID,
			&h.SourceNodeID, &h.TargetNodeID,
			&pkgJSON, &h.HandoffState,
			&h.CreatedAt, &h.CompletedAt, &h.ResultSummary,
		); err != nil {
			return nil, err
		}
		if len(pkgJSON) > 0 {
			if err := json.Unmarshal(pkgJSON, &h.HandoffPackage); err != nil {
				return nil, fmt.Errorf("unmarshal handoff_package: %w", err)
			}
		}
		results = append(results, h)
	}
	return results, rows.Err()
}

func (s *PostgresStateStore) ListAllHandoffs(ctx context.Context) ([]contractshandoff.HandoffRecord, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT handoff_id, parent_task_id, child_task_id, source_node_id, target_node_id, handoff_package, handoff_state, created_at, completed_at, result_summary FROM handoffs ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []contractshandoff.HandoffRecord
	for rows.Next() {
		var h contractshandoff.HandoffRecord
		var pkgJSON []byte
		if err := rows.Scan(
			&h.HandoffID, &h.ParentTaskID, &h.ChildTaskID,
			&h.SourceNodeID, &h.TargetNodeID,
			&pkgJSON, &h.HandoffState,
			&h.CreatedAt, &h.CompletedAt, &h.ResultSummary,
		); err != nil {
			return nil, err
		}
		if len(pkgJSON) > 0 {
			if err := json.Unmarshal(pkgJSON, &h.HandoffPackage); err != nil {
				return nil, fmt.Errorf("unmarshal handoff_package: %w", err)
			}
		}
		results = append(results, h)
	}
	return results, rows.Err()
}

func (s *PostgresStateStore) AppendEvent(ctx context.Context, event contractsruntime.TaskEvent) error {
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO task_events (event_id, trace_id, task_id, handoff_id, node_id, event_type, event_time, payload, actor) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		event.EventID, event.TraceID, event.TaskID, event.HandoffID, event.NodeID,
		event.EventType, event.EventTime, payloadJSON, event.Actor,
	)
	return err
}

func (s *PostgresStateStore) QueryEvents(ctx context.Context, taskID string) ([]contractsruntime.TaskEvent, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT event_id, trace_id, task_id, handoff_id, node_id, event_type, event_time, payload, actor FROM task_events WHERE task_id = $1 ORDER BY event_time`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []contractsruntime.TaskEvent
	for rows.Next() {
		var e contractsruntime.TaskEvent
		var payloadJSON []byte
		if err := rows.Scan(
			&e.EventID, &e.TraceID, &e.TaskID, &e.HandoffID, &e.NodeID,
			&e.EventType, &e.EventTime, &payloadJSON, &e.Actor,
		); err != nil {
			return nil, err
		}
		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &e.Payload); err != nil {
				return nil, fmt.Errorf("unmarshal event payload: %w", err)
			}
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (s *PostgresStateStore) SaveInstallRecord(ctx context.Context, record contractsinstall.InstallRecord) error {
	stepsJSON, err := json.Marshal(record.InstallSteps)
	if err != nil {
		return fmt.Errorf("marshal install steps: %w", err)
	}
	resultJSON, err := json.Marshal(record.InstallResult)
	if err != nil {
		return fmt.Errorf("marshal install result: %w", err)
	}
	rollbackJSON, err := json.Marshal(record.RollbackResult)
	if err != nil {
		return fmt.Errorf("marshal rollback result: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO install_records (install_id, package_ref, target_node_id, execution_state, manifest_checksum, install_steps, install_result, rollback_result, created_at, completed_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 ON CONFLICT (install_id) DO UPDATE SET
		   package_ref = EXCLUDED.package_ref,
		   target_node_id = EXCLUDED.target_node_id,
		   execution_state = EXCLUDED.execution_state,
		   manifest_checksum = EXCLUDED.manifest_checksum,
		   install_steps = EXCLUDED.install_steps,
		   install_result = EXCLUDED.install_result,
		   rollback_result = EXCLUDED.rollback_result,
		   completed_at = EXCLUDED.completed_at`,
		record.InstallID, record.PackageRef, record.TargetNodeID, record.ExecutionState,
		record.ManifestChecksum, stepsJSON, resultJSON, rollbackJSON, record.CreatedAt, record.CompletedAt,
	)
	return err
}

func (s *PostgresStateStore) GetInstallRecord(ctx context.Context, installID string) (contractsinstall.InstallRecord, error) {
	var record contractsinstall.InstallRecord
	var stepsJSON, resultJSON, rollbackJSON []byte
	err := s.queryDB.QueryRowContext(
		ctx,
		`SELECT install_id, package_ref, target_node_id, execution_state, manifest_checksum, install_steps, install_result, rollback_result, created_at, completed_at
		 FROM install_records WHERE install_id = $1`,
		installID,
	).Scan(
		&record.InstallID, &record.PackageRef, &record.TargetNodeID, &record.ExecutionState,
		&record.ManifestChecksum, &stepsJSON, &resultJSON, &rollbackJSON, &record.CreatedAt, &record.CompletedAt,
	)
	if err != nil {
		return contractsinstall.InstallRecord{}, err
	}
	if len(stepsJSON) > 0 {
		if err := json.Unmarshal(stepsJSON, &record.InstallSteps); err != nil {
			return contractsinstall.InstallRecord{}, fmt.Errorf("unmarshal install steps: %w", err)
		}
	}
	if len(resultJSON) > 0 {
		var result contractsinstall.InstallResult
		if err := json.Unmarshal(resultJSON, &result); err != nil {
			return contractsinstall.InstallRecord{}, fmt.Errorf("unmarshal install result: %w", err)
		}
		record.InstallResult = &result
	}
	if len(rollbackJSON) > 0 {
		var result contractsinstall.RollbackResult
		if err := json.Unmarshal(rollbackJSON, &result); err != nil {
			return contractsinstall.InstallRecord{}, fmt.Errorf("unmarshal rollback result: %w", err)
		}
		record.RollbackResult = &result
	}
	return record, nil
}

func (s *PostgresStateStore) ListInstallRecords(ctx context.Context) ([]contractsinstall.InstallRecord, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT install_id, package_ref, target_node_id, execution_state, manifest_checksum, install_steps, install_result, rollback_result, created_at, completed_at
		 FROM install_records ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []contractsinstall.InstallRecord
	for rows.Next() {
		var record contractsinstall.InstallRecord
		var stepsJSON, resultJSON, rollbackJSON []byte
		if err := rows.Scan(
			&record.InstallID, &record.PackageRef, &record.TargetNodeID, &record.ExecutionState,
			&record.ManifestChecksum, &stepsJSON, &resultJSON, &rollbackJSON, &record.CreatedAt, &record.CompletedAt,
		); err != nil {
			return nil, err
		}
		if len(stepsJSON) > 0 {
			if err := json.Unmarshal(stepsJSON, &record.InstallSteps); err != nil {
				return nil, fmt.Errorf("unmarshal install steps: %w", err)
			}
		}
		if len(resultJSON) > 0 {
			var result contractsinstall.InstallResult
			if err := json.Unmarshal(resultJSON, &result); err != nil {
				return nil, fmt.Errorf("unmarshal install result: %w", err)
			}
			record.InstallResult = &result
		}
		if len(rollbackJSON) > 0 {
			var result contractsinstall.RollbackResult
			if err := json.Unmarshal(rollbackJSON, &result); err != nil {
				return nil, fmt.Errorf("unmarshal rollback result: %w", err)
			}
			record.RollbackResult = &result
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (s *PostgresStateStore) ListInstallRecordsFiltered(ctx context.Context, state string, nodeID string, limit int, offset int) ([]contractsinstall.InstallRecord, error) {
	var conditions []string
	var args []any
	argIdx := 1
	if state != "" {
		conditions = append(conditions, fmt.Sprintf("execution_state = $%d", argIdx))
		args = append(args, state)
		argIdx++
	}
	if nodeID != "" {
		conditions = append(conditions, fmt.Sprintf("target_node_id = $%d", argIdx))
		args = append(args, nodeID)
		argIdx++
	}
	query := `SELECT install_id, package_ref, target_node_id, execution_state, manifest_checksum, install_steps, install_result, rollback_result, created_at, completed_at FROM install_records`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, limit)
		argIdx++
	}
	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, offset)
	}

	rows, err := s.queryDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []contractsinstall.InstallRecord
	for rows.Next() {
		var record contractsinstall.InstallRecord
		var stepsJSON, resultJSON, rollbackJSON []byte
		if err := rows.Scan(
			&record.InstallID, &record.PackageRef, &record.TargetNodeID, &record.ExecutionState,
			&record.ManifestChecksum, &stepsJSON, &resultJSON, &rollbackJSON, &record.CreatedAt, &record.CompletedAt,
		); err != nil {
			return nil, err
		}
		if len(stepsJSON) > 0 {
			if err := json.Unmarshal(stepsJSON, &record.InstallSteps); err != nil {
				return nil, fmt.Errorf("unmarshal install steps: %w", err)
			}
		}
			if len(resultJSON) > 0 {
				var result contractsinstall.InstallResult
				if err := json.Unmarshal(resultJSON, &result); err != nil {
					return nil, fmt.Errorf("unmarshal install result: %w", err)
				}
				record.InstallResult = &result
			}
			if len(rollbackJSON) > 0 {
				var result contractsinstall.RollbackResult
				if err := json.Unmarshal(rollbackJSON, &result); err != nil {
					return nil, fmt.Errorf("unmarshal rollback result: %w", err)
				}
				record.RollbackResult = &result
			}
			records = append(records, record)
		}
		return records, rows.Err()
	}

func (s *PostgresStateStore) SaveGovernanceRecord(ctx context.Context, record contractsgovernance.GovernanceRecord) error {
	_, err := s.execDB.ExecContext(
		ctx,
		`INSERT INTO governance_records (record_id, action, target_type, target_id, actor, status, reason, proposed_at, approved_at, approved_by, executed_at, result)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 ON CONFLICT (record_id) DO UPDATE SET
		   action = EXCLUDED.action,
		   target_type = EXCLUDED.target_type,
		   target_id = EXCLUDED.target_id,
		   actor = EXCLUDED.actor,
		   status = EXCLUDED.status,
		   reason = EXCLUDED.reason,
		   approved_at = EXCLUDED.approved_at,
		   approved_by = EXCLUDED.approved_by,
		   executed_at = EXCLUDED.executed_at,
		   result = EXCLUDED.result`,
		record.RecordID, record.Action, record.TargetType, record.TargetID,
		record.Actor, record.Status, record.Reason, record.ProposedAt,
		record.ApprovedAt, record.ApprovedBy, record.ExecutedAt, record.Result,
	)
	return err
}

func (s *PostgresStateStore) GetGovernanceRecord(ctx context.Context, recordID string) (contractsgovernance.GovernanceRecord, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT record_id, action, target_type, target_id, actor, status, reason, proposed_at, approved_at, approved_by, executed_at, result
		 FROM governance_records WHERE record_id = $1`,
		recordID,
	)
	var r contractsgovernance.GovernanceRecord
	if err := row.Scan(
		&r.RecordID, &r.Action, &r.TargetType, &r.TargetID,
		&r.Actor, &r.Status, &r.Reason, &r.ProposedAt,
		&r.ApprovedAt, &r.ApprovedBy, &r.ExecutedAt, &r.Result,
	); err != nil {
		return contractsgovernance.GovernanceRecord{}, err
	}
	return r, nil
}

func (s *PostgresStateStore) ListGovernanceRecords(ctx context.Context) ([]contractsgovernance.GovernanceRecord, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT record_id, action, target_type, target_id, actor, status, reason, proposed_at, approved_at, approved_by, executed_at, result
		 FROM governance_records ORDER BY proposed_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []contractsgovernance.GovernanceRecord
	for rows.Next() {
		var r contractsgovernance.GovernanceRecord
		if err := rows.Scan(
			&r.RecordID, &r.Action, &r.TargetType, &r.TargetID,
			&r.Actor, &r.Status, &r.Reason, &r.ProposedAt,
			&r.ApprovedAt, &r.ApprovedBy, &r.ExecutedAt, &r.Result,
		); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (s *PostgresStateStore) ListGovernanceRecordsFiltered(ctx context.Context, action string, status string) ([]contractsgovernance.GovernanceRecord, error) {
	var conditions []string
	var args []any
	argIdx := 1
	if action != "" {
		conditions = append(conditions, fmt.Sprintf("action = $%d", argIdx))
		args = append(args, action)
		argIdx++
	}
	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, status)
		argIdx++
	}
	query := `SELECT record_id, action, target_type, target_id, actor, status, reason, proposed_at, approved_at, approved_by, executed_at, result FROM governance_records`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY proposed_at"

	rows, err := s.queryDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []contractsgovernance.GovernanceRecord
	for rows.Next() {
		var r contractsgovernance.GovernanceRecord
		if err := rows.Scan(
			&r.RecordID, &r.Action, &r.TargetType, &r.TargetID,
			&r.Actor, &r.Status, &r.Reason, &r.ProposedAt,
			&r.ApprovedAt, &r.ApprovedBy, &r.ExecutedAt, &r.Result,
		); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (s *PostgresStateStore) SaveAuditEvent(ctx context.Context, event contractsaudit.AuditEvent) error {
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal audit payload: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO audit_events (event_id, event_type, actor, target_type, target_id, event_time, payload)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (event_id) DO UPDATE SET
		   event_type = EXCLUDED.event_type,
		   actor = EXCLUDED.actor,
		   target_type = EXCLUDED.target_type,
		   target_id = EXCLUDED.target_id,
		   event_time = EXCLUDED.event_time,
		   payload = EXCLUDED.payload`,
		event.EventID, event.EventType, event.Actor, event.TargetType, event.TargetID,
		event.Timestamp, payloadJSON,
	)
	return err
}

func (s *PostgresStateStore) GetAuditEvent(ctx context.Context, eventID string) (contractsaudit.AuditEvent, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT event_id, event_type, actor, target_type, target_id, event_time, payload FROM audit_events WHERE event_id = $1`,
		eventID,
	)
	var e contractsaudit.AuditEvent
	var payloadJSON []byte
	if err := row.Scan(
		&e.EventID, &e.EventType, &e.Actor, &e.TargetType, &e.TargetID,
		&e.Timestamp, &payloadJSON,
	); err != nil {
		return contractsaudit.AuditEvent{}, err
	}
	if len(payloadJSON) > 0 {
		if err := json.Unmarshal(payloadJSON, &e.Payload); err != nil {
			return contractsaudit.AuditEvent{}, fmt.Errorf("unmarshal audit payload: %w", err)
		}
	}
	return e, nil
}

func (s *PostgresStateStore) ListAuditEvents(ctx context.Context) ([]contractsaudit.AuditEvent, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT event_id, event_type, actor, target_type, target_id, event_time, payload FROM audit_events ORDER BY event_time DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []contractsaudit.AuditEvent
	for rows.Next() {
		var e contractsaudit.AuditEvent
		var payloadJSON []byte
		if err := rows.Scan(
			&e.EventID, &e.EventType, &e.Actor, &e.TargetType, &e.TargetID,
			&e.Timestamp, &payloadJSON,
		); err != nil {
			return nil, err
		}
		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &e.Payload); err != nil {
				return nil, fmt.Errorf("unmarshal audit payload: %w", err)
			}
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (s *PostgresStateStore) SavePackage(ctx context.Context, pkg contractspkg.PackageRecord) error {
	_, err := s.execDB.ExecContext(
		ctx,
		`INSERT INTO packages (name, latest_version, description, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (name) DO UPDATE SET
		   latest_version = EXCLUDED.latest_version,
		   description = EXCLUDED.description,
		   updated_at = EXCLUDED.updated_at`,
		pkg.Name, pkg.LatestVersion, pkg.Description, pkg.CreatedAt, pkg.UpdatedAt,
	)
	return err
}

func (s *PostgresStateStore) GetPackage(ctx context.Context, name string) (contractspkg.PackageRecord, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT name, latest_version, description, created_at, updated_at FROM packages WHERE name = $1`,
		name,
	)
	var pkg contractspkg.PackageRecord
	if err := row.Scan(
		&pkg.Name, &pkg.LatestVersion, &pkg.Description, &pkg.CreatedAt, &pkg.UpdatedAt,
	); err != nil {
		return contractspkg.PackageRecord{}, err
	}
	return pkg, nil
}

func (s *PostgresStateStore) ListPackages(ctx context.Context) ([]contractspkg.PackageRecord, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT name, latest_version, description, created_at, updated_at FROM packages ORDER BY name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pkgs []contractspkg.PackageRecord
	for rows.Next() {
		var pkg contractspkg.PackageRecord
		if err := rows.Scan(
			&pkg.Name, &pkg.LatestVersion, &pkg.Description, &pkg.CreatedAt, &pkg.UpdatedAt,
		); err != nil {
			return nil, err
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs, rows.Err()
}

func (s *PostgresStateStore) SavePackageVersion(ctx context.Context, pv contractspkg.PackageVersion) error {
	manifestJSON, err := json.Marshal(pv.Manifest)
	if err != nil {
		return fmt.Errorf("marshal package manifest: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO package_versions (name, version, checksum, manifest, compatible, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (name, version) DO UPDATE SET
		   checksum = EXCLUDED.checksum,
		   manifest = EXCLUDED.manifest,
		   compatible = EXCLUDED.compatible`,
		pv.Name, pv.Version, pv.Checksum, manifestJSON, pv.Compatible, pv.CreatedAt,
	)
	return err
}

func (s *PostgresStateStore) GetPackageVersion(ctx context.Context, name string, version string) (contractspkg.PackageVersion, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT name, version, checksum, manifest, compatible, created_at FROM package_versions WHERE name = $1 AND version = $2`,
		name, version,
	)
	var pv contractspkg.PackageVersion
	var manifestJSON []byte
	if err := row.Scan(
		&pv.Name, &pv.Version, &pv.Checksum, &manifestJSON, &pv.Compatible, &pv.CreatedAt,
	); err != nil {
		return contractspkg.PackageVersion{}, err
	}
	if len(manifestJSON) > 0 {
		if err := json.Unmarshal(manifestJSON, &pv.Manifest); err != nil {
			return contractspkg.PackageVersion{}, fmt.Errorf("unmarshal package manifest: %w", err)
		}
	}
	return pv, nil
}

func (s *PostgresStateStore) ListPackageVersions(ctx context.Context, name string) ([]contractspkg.PackageVersion, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT name, version, checksum, manifest, compatible, created_at FROM package_versions WHERE name = $1 ORDER BY created_at`,
		name,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []contractspkg.PackageVersion
	for rows.Next() {
		var pv contractspkg.PackageVersion
		var manifestJSON []byte
		if err := rows.Scan(
			&pv.Name, &pv.Version, &pv.Checksum, &manifestJSON, &pv.Compatible, &pv.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(manifestJSON) > 0 {
			if err := json.Unmarshal(manifestJSON, &pv.Manifest); err != nil {
				return nil, fmt.Errorf("unmarshal package manifest: %w", err)
			}
		}
		results = append(results, pv)
	}
	return results, rows.Err()
}

func (s *PostgresStateStore) SaveMetaMemberConfig(ctx context.Context, role string, config map[string]any) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshal meta_member_config: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO meta_member_configs (role, config, updated_at)
		 VALUES ($1, $2, NOW())
		 ON CONFLICT (role) DO UPDATE SET
		   config = EXCLUDED.config,
		   updated_at = EXCLUDED.updated_at`,
		role, configJSON,
	)
	return err
}

func (s *PostgresStateStore) GetMetaMemberConfig(ctx context.Context, role string) (map[string]any, error) {
	var configJSON []byte
	err := s.queryDB.QueryRowContext(
		ctx,
		`SELECT config FROM meta_member_configs WHERE role = $1`,
		role,
	).Scan(&configJSON)
	if err != nil {
		return nil, err
	}
	var config map[string]any
	if len(configJSON) > 0 {
		if err := json.Unmarshal(configJSON, &config); err != nil {
			return nil, fmt.Errorf("unmarshal meta_member_config: %w", err)
		}
	}
	return config, nil
}

func (s *PostgresStateStore) SaveWorkflowTemplate(ctx context.Context, tpl contractswf.WorkflowTemplate) error {
	stepsJSON, err := json.Marshal(tpl.Steps)
	if err != nil {
		return fmt.Errorf("marshal workflow steps: %w", err)
	}
	errJSON, err := json.Marshal(tpl.ErrorHandling)
	if err != nil {
		return fmt.Errorf("marshal error_handling: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO workflow_templates (id, name, version, description, steps, error_handling, created_by, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 ON CONFLICT (id) DO UPDATE SET
		   name = EXCLUDED.name,
		   version = EXCLUDED.version,
		   description = EXCLUDED.description,
		   steps = EXCLUDED.steps,
		   error_handling = EXCLUDED.error_handling,
		   created_by = EXCLUDED.created_by,
		   status = EXCLUDED.status,
		   updated_at = EXCLUDED.updated_at`,
		tpl.ID, tpl.Name, tpl.Version, tpl.Description, stepsJSON, errJSON, tpl.CreatedBy, string(tpl.Status), tpl.CreatedAt, tpl.UpdatedAt,
	)
	return err
}

func (s *PostgresStateStore) GetWorkflowTemplate(ctx context.Context, id string) (contractswf.WorkflowTemplate, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT id, name, version, description, steps, error_handling, created_by, status, created_at, updated_at FROM workflow_templates WHERE id = $1`,
		id,
	)
	var tpl contractswf.WorkflowTemplate
	var stepsJSON, errJSON []byte
	var statusStr string
	if err := row.Scan(
		&tpl.ID, &tpl.Name, &tpl.Version, &tpl.Description,
		&stepsJSON, &errJSON, &tpl.CreatedBy, &statusStr,
		&tpl.CreatedAt, &tpl.UpdatedAt,
	); err != nil {
		return contractswf.WorkflowTemplate{}, err
	}
	tpl.Status = contractswf.TemplateStatus(statusStr)
	if len(stepsJSON) > 0 {
		if err := json.Unmarshal(stepsJSON, &tpl.Steps); err != nil {
			return contractswf.WorkflowTemplate{}, fmt.Errorf("unmarshal workflow steps: %w", err)
		}
	}
	if len(errJSON) > 0 {
		if err := json.Unmarshal(errJSON, &tpl.ErrorHandling); err != nil {
			return contractswf.WorkflowTemplate{}, fmt.Errorf("unmarshal error_handling: %w", err)
		}
	}
	return tpl, nil
}

func (s *PostgresStateStore) ListWorkflowTemplates(ctx context.Context) ([]contractswf.WorkflowTemplate, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT id, name, version, description, steps, error_handling, created_by, status, created_at, updated_at FROM workflow_templates ORDER BY name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []contractswf.WorkflowTemplate
	for rows.Next() {
		var tpl contractswf.WorkflowTemplate
		var stepsJSON, errJSON []byte
		var statusStr string
		if err := rows.Scan(
			&tpl.ID, &tpl.Name, &tpl.Version, &tpl.Description,
			&stepsJSON, &errJSON, &tpl.CreatedBy, &statusStr,
			&tpl.CreatedAt, &tpl.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tpl.Status = contractswf.TemplateStatus(statusStr)
		if len(stepsJSON) > 0 {
			if err := json.Unmarshal(stepsJSON, &tpl.Steps); err != nil {
				return nil, fmt.Errorf("unmarshal workflow steps: %w", err)
			}
		}
		if len(errJSON) > 0 {
			if err := json.Unmarshal(errJSON, &tpl.ErrorHandling); err != nil {
				return nil, fmt.Errorf("unmarshal error_handling: %w", err)
			}
		}
		templates = append(templates, tpl)
	}
	return templates, rows.Err()
}

func (s *PostgresStateStore) ListWorkflowTemplatesFiltered(ctx context.Context, status string) ([]contractswf.WorkflowTemplate, error) {
	var conditions []string
	var args []any
	argIdx := 1
	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, status)
		argIdx++
	}
	query := `SELECT id, name, version, description, steps, error_handling, created_by, status, created_at, updated_at FROM workflow_templates`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY name"

	rows, err := s.queryDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []contractswf.WorkflowTemplate
	for rows.Next() {
		var tpl contractswf.WorkflowTemplate
		var stepsJSON, errJSON []byte
		var statusStr string
		if err := rows.Scan(
			&tpl.ID, &tpl.Name, &tpl.Version, &tpl.Description,
			&stepsJSON, &errJSON, &tpl.CreatedBy, &statusStr,
			&tpl.CreatedAt, &tpl.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tpl.Status = contractswf.TemplateStatus(statusStr)
		if len(stepsJSON) > 0 {
			if err := json.Unmarshal(stepsJSON, &tpl.Steps); err != nil {
				return nil, fmt.Errorf("unmarshal workflow steps: %w", err)
			}
		}
		if len(errJSON) > 0 {
			if err := json.Unmarshal(errJSON, &tpl.ErrorHandling); err != nil {
				return nil, fmt.Errorf("unmarshal error_handling: %w", err)
			}
		}
		templates = append(templates, tpl)
	}
	return templates, rows.Err()
}

func (s *PostgresStateStore) SaveWorkflowInstance(ctx context.Context, inst contractswf.WorkflowInstance) error {
	resultsJSON, err := json.Marshal(inst.StepResults)
	if err != nil {
		return fmt.Errorf("marshal step_results: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO workflow_instances (id, template_id, template_version, status, current_step, step_results, task_id, created_at, completed_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 ON CONFLICT (id) DO UPDATE SET
		   template_id = EXCLUDED.template_id,
		   template_version = EXCLUDED.template_version,
		   status = EXCLUDED.status,
		   current_step = EXCLUDED.current_step,
		   step_results = EXCLUDED.step_results,
		   task_id = EXCLUDED.task_id,
		   completed_at = EXCLUDED.completed_at`,
		inst.ID, inst.TemplateID, inst.TemplateVer, string(inst.Status), inst.CurrentStep,
		resultsJSON, inst.TaskID, inst.CreatedAt, inst.CompletedAt,
	)
	return err
}

func (s *PostgresStateStore) GetWorkflowInstance(ctx context.Context, id string) (contractswf.WorkflowInstance, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT id, template_id, template_version, status, current_step, step_results, task_id, created_at, completed_at FROM workflow_instances WHERE id = $1`,
		id,
	)
	var inst contractswf.WorkflowInstance
	var resultsJSON []byte
	var statusStr string
	if err := row.Scan(
		&inst.ID, &inst.TemplateID, &inst.TemplateVer, &statusStr,
		&inst.CurrentStep, &resultsJSON, &inst.TaskID,
		&inst.CreatedAt, &inst.CompletedAt,
	); err != nil {
		return contractswf.WorkflowInstance{}, err
	}
	inst.Status = contractswf.InstanceStatus(statusStr)
	if len(resultsJSON) > 0 {
		if err := json.Unmarshal(resultsJSON, &inst.StepResults); err != nil {
			return contractswf.WorkflowInstance{}, fmt.Errorf("unmarshal step_results: %w", err)
		}
	}
	return inst, nil
}

func (s *PostgresStateStore) ListWorkflowInstances(ctx context.Context) ([]contractswf.WorkflowInstance, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT id, template_id, template_version, status, current_step, step_results, task_id, created_at, completed_at FROM workflow_instances ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instances []contractswf.WorkflowInstance
	for rows.Next() {
		var inst contractswf.WorkflowInstance
		var resultsJSON []byte
		var statusStr string
		if err := rows.Scan(
			&inst.ID, &inst.TemplateID, &inst.TemplateVer, &statusStr,
			&inst.CurrentStep, &resultsJSON, &inst.TaskID,
			&inst.CreatedAt, &inst.CompletedAt,
		); err != nil {
			return nil, err
		}
		inst.Status = contractswf.InstanceStatus(statusStr)
		if len(resultsJSON) > 0 {
			if err := json.Unmarshal(resultsJSON, &inst.StepResults); err != nil {
				return nil, fmt.Errorf("unmarshal step_results: %w", err)
			}
		}
		instances = append(instances, inst)
	}
	return instances, rows.Err()
}

func (s *PostgresStateStore) SaveNodeAgentCatalog(ctx context.Context, nodeID string, version string, agents []contractsnode.AgentAdvertisement) error {
	agentsJSON, err := json.Marshal(agents)
	if err != nil {
		return fmt.Errorf("marshal agents: %w", err)
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO node_agent_catalogs (node_id, catalog_version, agents_json, advertised_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (node_id) DO UPDATE SET
		   catalog_version = EXCLUDED.catalog_version,
		   agents_json = EXCLUDED.agents_json,
		   advertised_at = EXCLUDED.advertised_at`,
		nodeID, version, agentsJSON,
	)
	return err
}

func (s *PostgresStateStore) GetNodeAgentCatalog(ctx context.Context, nodeID string) (string, []contractsnode.AgentAdvertisement, error) {
	var version string
	var agentsJSON []byte
	if err := s.queryDB.QueryRowContext(
		ctx,
		`SELECT catalog_version, agents_json FROM node_agent_catalogs WHERE node_id = $1`,
		nodeID,
	).Scan(&version, &agentsJSON); err != nil {
		return "", nil, err
	}
	var agents []contractsnode.AgentAdvertisement
	if len(agentsJSON) > 0 {
		if err := json.Unmarshal(agentsJSON, &agents); err != nil {
			return "", nil, fmt.Errorf("unmarshal agents: %w", err)
		}
	}
	return version, agents, nil
}

func (s *PostgresStateStore) SaveAdmissionReport(ctx context.Context, report contractsadmission.AdmissionReport) error {
	compatJSON, err := json.Marshal(report.Compatibility)
	if err != nil {
		return fmt.Errorf("marshal compatibility: %w", err)
	}
	securityJSON, err := json.Marshal(report.Security)
	if err != nil {
		return fmt.Errorf("marshal security: %w", err)
	}
	qualityJSON, err := json.Marshal(report.Quality)
	if err != nil {
		return fmt.Errorf("marshal quality: %w", err)
	}
	var adapterDraft *string
	if report.AdapterDraft != nil {
		adapterDraft = report.AdapterDraft
	}
	_, err = s.execDB.ExecContext(
		ctx,
		`INSERT INTO admission_reports (id, agent_name, source, compatibility, security, quality, recommendation, adapter_draft_path, reviewed_by, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 ON CONFLICT (id) DO UPDATE SET
		   agent_name = EXCLUDED.agent_name,
		   source = EXCLUDED.source,
		   compatibility = EXCLUDED.compatibility,
		   security = EXCLUDED.security,
		   quality = EXCLUDED.quality,
		   recommendation = EXCLUDED.recommendation,
		   adapter_draft_path = EXCLUDED.adapter_draft_path,
		   reviewed_by = EXCLUDED.reviewed_by,
		   status = EXCLUDED.status,
		   created_at = EXCLUDED.created_at`,
		report.ID, report.AgentName, report.Source,
		compatJSON, securityJSON, qualityJSON,
		report.Recommendation, adapterDraft, report.ReviewedBy,
		string(report.Status), report.CreatedAt,
	)
	return err
}

func (s *PostgresStateStore) GetAdmissionReport(ctx context.Context, id string) (contractsadmission.AdmissionReport, error) {
	row := s.queryDB.QueryRowContext(
		ctx,
		`SELECT id, agent_name, source, compatibility, security, quality, recommendation, adapter_draft_path, reviewed_by, status, created_at FROM admission_reports WHERE id = $1`,
		id,
	)
	var r contractsadmission.AdmissionReport
	var compatJSON, securityJSON, qualityJSON []byte
	var statusStr string
	if err := row.Scan(
		&r.ID, &r.AgentName, &r.Source,
		&compatJSON, &securityJSON, &qualityJSON,
		&r.Recommendation, &r.AdapterDraft, &r.ReviewedBy,
		&statusStr, &r.CreatedAt,
	); err != nil {
		return contractsadmission.AdmissionReport{}, err
	}
	r.Status = contractsadmission.AdmissionStatus(statusStr)
	if len(compatJSON) > 0 {
		if err := json.Unmarshal(compatJSON, &r.Compatibility); err != nil {
			return contractsadmission.AdmissionReport{}, fmt.Errorf("unmarshal compatibility: %w", err)
		}
	}
	if len(securityJSON) > 0 {
		if err := json.Unmarshal(securityJSON, &r.Security); err != nil {
			return contractsadmission.AdmissionReport{}, fmt.Errorf("unmarshal security: %w", err)
		}
	}
	if len(qualityJSON) > 0 {
		if err := json.Unmarshal(qualityJSON, &r.Quality); err != nil {
			return contractsadmission.AdmissionReport{}, fmt.Errorf("unmarshal quality: %w", err)
		}
	}
	return r, nil
}

func (s *PostgresStateStore) ListAdmissionReports(ctx context.Context) ([]contractsadmission.AdmissionReport, error) {
	rows, err := s.queryDB.QueryContext(
		ctx,
		`SELECT id, agent_name, source, compatibility, security, quality, recommendation, adapter_draft_path, reviewed_by, status, created_at FROM admission_reports ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []contractsadmission.AdmissionReport
	for rows.Next() {
		var r contractsadmission.AdmissionReport
		var compatJSON, securityJSON, qualityJSON []byte
		var statusStr string
		if err := rows.Scan(
			&r.ID, &r.AgentName, &r.Source,
			&compatJSON, &securityJSON, &qualityJSON,
			&r.Recommendation, &r.AdapterDraft, &r.ReviewedBy,
			&statusStr, &r.CreatedAt,
		); err != nil {
			return nil, err
		}
		r.Status = contractsadmission.AdmissionStatus(statusStr)
		if len(compatJSON) > 0 {
			if err := json.Unmarshal(compatJSON, &r.Compatibility); err != nil {
				return nil, fmt.Errorf("unmarshal compatibility: %w", err)
			}
		}
		if len(securityJSON) > 0 {
			if err := json.Unmarshal(securityJSON, &r.Security); err != nil {
				return nil, fmt.Errorf("unmarshal security: %w", err)
			}
		}
		if len(qualityJSON) > 0 {
			if err := json.Unmarshal(qualityJSON, &r.Quality); err != nil {
				return nil, fmt.Errorf("unmarshal quality: %w", err)
			}
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

var _ StateStore = (*PostgresStateStore)(nil)
