package timetable

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ParamSpec is one task parameter (raw JSON value) for authoring.
type ParamSpec struct {
	Value json.RawMessage `json:"value"`
}

// TaskSpec describes a chain step to create.
type TaskSpec struct {
	TaskName           *string     `json:"task_name"`
	Kind               string      `json:"kind"`
	Command            string      `json:"command"`
	RunAs              *string     `json:"run_as"`
	DatabaseConnection *string     `json:"database_connection"`
	IgnoreError        bool        `json:"ignore_error"`
	Autonomous         bool        `json:"autonomous"`
	Timeout            int         `json:"timeout"`
	Parameters         []ParamSpec `json:"parameters"`
}

// ChainSpec is the full authoring payload for a chain and its ordered tasks.
type ChainSpec struct {
	ChainName          string     `json:"chain_name"`
	RunAt              *string    `json:"run_at"`
	MaxInstances       *int       `json:"max_instances"`
	Timeout            int        `json:"timeout"`
	Live               bool       `json:"live"`
	SelfDestruct       bool       `json:"self_destruct"`
	ExclusiveExecution bool       `json:"exclusive_execution"`
	ClientName         *string    `json:"client_name"`
	OnError            *string    `json:"on_error"`
	Tasks              []TaskSpec `json:"tasks"`
}

func emptyToNil(p *string) any {
	if p == nil || *p == "" {
		return nil
	}
	return *p
}

// simple forces pgx's simple query protocol so text literals coerce into the
// timetable.cron domain, command_kind enum, and jsonb without OID lookups.
const simple = pgx.QueryExecModeSimpleProtocol

// CreateChain inserts a chain with its tasks and parameters in one transaction,
// returning the new chain id.
func CreateChain(ctx context.Context, pool *pgxpool.Pool, schema string, spec ChainSpec) (int64, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	err = tx.QueryRow(ctx, "INSERT INTO "+tbl(schema, "chain")+
		" (chain_name, run_at, max_instances, timeout, live, self_destruct, exclusive_execution, client_name, on_error)"+
		" VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING chain_id",
		simple, spec.ChainName, emptyToNil(spec.RunAt), spec.MaxInstances, spec.Timeout, spec.Live,
		spec.SelfDestruct, spec.ExclusiveExecution, emptyToNil(spec.ClientName), emptyToNil(spec.OnError),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert chain: %w", err)
	}
	if err := insertTasks(ctx, tx, schema, id, spec.Tasks); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// UpdateChain replaces the chain's fields and its full task list in one
// transaction (form-based full replace).
func UpdateChain(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64, spec ChainSpec) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, "UPDATE "+tbl(schema, "chain")+
		" SET chain_name=$2, run_at=$3, max_instances=$4, timeout=$5, live=$6, self_destruct=$7,"+
		" exclusive_execution=$8, client_name=$9, on_error=$10 WHERE chain_id=$1",
		simple, chainID, spec.ChainName, emptyToNil(spec.RunAt), spec.MaxInstances, spec.Timeout, spec.Live,
		spec.SelfDestruct, spec.ExclusiveExecution, emptyToNil(spec.ClientName), emptyToNil(spec.OnError),
	)
	if err != nil {
		return fmt.Errorf("update chain: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("chain %d not found", chainID)
	}
	if _, err := tx.Exec(ctx, "DELETE FROM "+tbl(schema, "task")+" WHERE chain_id=$1", chainID); err != nil {
		return fmt.Errorf("clear tasks: %w", err)
	}
	if err := insertTasks(ctx, tx, schema, chainID, spec.Tasks); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func insertTasks(ctx context.Context, tx pgx.Tx, schema string, chainID int64, tasks []TaskSpec) error {
	for i, t := range tasks {
		kind := t.Kind
		if kind == "" {
			kind = "SQL"
		}
		var taskID int64
		err := tx.QueryRow(ctx, "INSERT INTO "+tbl(schema, "task")+
			" (chain_id, task_order, task_name, kind, command, run_as, database_connection, ignore_error, autonomous, timeout)"+
			" VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING task_id",
			simple, chainID, float64((i+1)*10), emptyToNil(t.TaskName), kind, t.Command,
			emptyToNil(t.RunAs), emptyToNil(t.DatabaseConnection), t.IgnoreError, t.Autonomous, t.Timeout,
		).Scan(&taskID)
		if err != nil {
			return fmt.Errorf("insert task %d: %w", i+1, err)
		}
		order := 0
		for _, p := range t.Parameters {
			if len(p.Value) == 0 {
				continue
			}
			order++
			if _, err := tx.Exec(ctx, "INSERT INTO "+tbl(schema, "parameter")+
				" (task_id, order_id, value) VALUES ($1,$2,$3::jsonb)",
				simple, taskID, order, string(p.Value)); err != nil {
				return fmt.Errorf("insert parameter %d.%d: %w", i+1, order, err)
			}
		}
	}
	return nil
}

// DeleteChain removes a chain; its tasks and parameters cascade.
func DeleteChain(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64) (bool, error) {
	tag, err := pool.Exec(ctx, "DELETE FROM "+tbl(schema, "chain")+" WHERE chain_id=$1", chainID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ExportChain renders a chain as a portable ChainSpec — the same shape
// CreateChain consumes, so export → import round-trips and powers clone.
func ExportChain(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64) (ChainSpec, error) {
	d, err := ChainByID(ctx, pool, schema, chainID)
	if err != nil {
		return ChainSpec{}, err
	}
	spec := ChainSpec{
		ChainName:          d.ChainName,
		RunAt:              d.RunAt,
		MaxInstances:       d.MaxInstances,
		Timeout:            d.Timeout,
		Live:               d.Live,
		SelfDestruct:       d.SelfDestruct,
		ExclusiveExecution: d.ExclusiveExecution,
		ClientName:         d.ClientName,
		OnError:            d.OnError,
		Tasks:              make([]TaskSpec, 0, len(d.Tasks)),
	}
	for _, t := range d.Tasks {
		ts := TaskSpec{
			TaskName:           t.TaskName,
			Kind:               t.Kind,
			Command:            t.Command,
			RunAs:              t.RunAs,
			DatabaseConnection: t.DatabaseConnection,
			IgnoreError:        t.IgnoreError,
			Autonomous:         t.Autonomous,
			Timeout:            t.Timeout,
			Parameters:         make([]ParamSpec, 0, len(t.Parameters)),
		}
		for _, p := range t.Parameters {
			ts.Parameters = append(ts.Parameters, ParamSpec{Value: p.Value})
		}
		spec.Tasks = append(spec.Tasks, ts)
	}
	return spec, nil
}
