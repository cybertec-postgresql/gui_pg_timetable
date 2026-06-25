package timetable

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ChainFilter paginates and filters the chain list.
type ChainFilter struct {
	Search string
	Limit  int
	Offset int
}

// ChainListItem is a chain summary for the list view.
type ChainListItem struct {
	ChainID            int64      `json:"chain_id"`
	ChainName          string     `json:"chain_name"`
	RunAt              *string    `json:"run_at"`
	MaxInstances       *int       `json:"max_instances"`
	Timeout            int        `json:"timeout"`
	Live               bool       `json:"live"`
	SelfDestruct       bool       `json:"self_destruct"`
	ExclusiveExecution bool       `json:"exclusive_execution"`
	ClientName         *string    `json:"client_name"`
	HasOnError         bool       `json:"has_on_error"`
	TaskCount          int        `json:"task_count"`
	LastRun            *time.Time `json:"last_run"`
	LastReturnCode     *int       `json:"last_return_code"`
}

// ListChains returns one page of chains (optionally filtered by name) with task
// counts and last-run status, plus the total matching count.
//
// Scale: the per-chain task count and last run are computed with LATERAL
// subqueries over only the page's chains (not every chain), and last-run reads
// hit execution_log(chain_id, last_run DESC) when that index exists (see
// EnsureReadIndexes). This keeps the chain list fast with thousands of chains
// and hundreds of thousands of executions, versus the old correlated
// subqueries that scanned execution_log once per chain.
func ListChains(ctx context.Context, pool *pgxpool.Pool, schema string, f ChainFilter) ([]ChainListItem, int, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	chainT := tbl(schema, "chain")

	where := ""
	args := []any{}
	if f.Search != "" {
		args = append(args, "%"+f.Search+"%")
		where = " WHERE chain_name ILIKE $1"
	}

	var total int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+chainT+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	limIdx, offIdx := strconv.Itoa(len(args)-1), strconv.Itoa(len(args))
	q := `
		SELECT c.chain_id, c.chain_name, c.run_at::text, c.max_instances, c.timeout,
		       c.live, c.self_destruct, c.exclusive_execution, c.client_name,
		       (c.on_error IS NOT NULL AND c.on_error <> '') AS has_on_error,
		       coalesce(tc.n, 0), lr.last_run, lr.returncode
		FROM (SELECT * FROM ` + chainT + where + ` ORDER BY chain_name LIMIT $` + limIdx + ` OFFSET $` + offIdx + `) c
		LEFT JOIN LATERAL (
		    SELECT count(*) AS n FROM ` + tbl(schema, "task") + ` t WHERE t.chain_id = c.chain_id
		) tc ON true
		LEFT JOIN LATERAL (
		    SELECT el.last_run, el.returncode FROM ` + tbl(schema, "execution_log") + ` el
		    WHERE el.chain_id = c.chain_id ORDER BY el.last_run DESC LIMIT 1
		) lr ON true
		ORDER BY c.chain_name`
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []ChainListItem{}
	for rows.Next() {
		var c ChainListItem
		if err := rows.Scan(&c.ChainID, &c.ChainName, &c.RunAt, &c.MaxInstances, &c.Timeout,
			&c.Live, &c.SelfDestruct, &c.ExclusiveExecution, &c.ClientName,
			&c.HasOnError, &c.TaskCount, &c.LastRun, &c.LastReturnCode); err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

// Param is a task parameter (raw JSON value, schema-aware on the client).
type Param struct {
	OrderID int             `json:"order_id"`
	Value   json.RawMessage `json:"value"`
}

// Task is one chain step (the pipeline node).
type Task struct {
	TaskID             int64   `json:"task_id"`
	TaskOrder          float64 `json:"task_order"`
	TaskName           *string `json:"task_name"`
	Kind               string  `json:"kind"`
	Command            string  `json:"command"`
	RunAs              *string `json:"run_as"`
	DatabaseConnection *string `json:"database_connection"`
	IgnoreError        bool    `json:"ignore_error"`
	Autonomous         bool    `json:"autonomous"`
	Timeout            int     `json:"timeout"`
	Parameters         []Param `json:"parameters"`
}

// ChainDetail is a chain plus its ordered tasks — the G1 pipeline payload.
type ChainDetail struct {
	ChainID            int64   `json:"chain_id"`
	ChainName          string  `json:"chain_name"`
	RunAt              *string `json:"run_at"`
	MaxInstances       *int    `json:"max_instances"`
	Timeout            int     `json:"timeout"`
	Live               bool    `json:"live"`
	SelfDestruct       bool    `json:"self_destruct"`
	ExclusiveExecution bool    `json:"exclusive_execution"`
	ClientName         *string `json:"client_name"`
	OnError            *string `json:"on_error"`
	Tasks              []Task  `json:"tasks"`
}

// ChainByID loads one chain with its ordered tasks and their parameters.
func ChainByID(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64) (ChainDetail, error) {
	var d ChainDetail
	err := pool.QueryRow(ctx, `
		SELECT chain_id, chain_name, run_at::text, max_instances, timeout,
		       live, self_destruct, exclusive_execution, client_name, on_error
		FROM `+tbl(schema, "chain")+` WHERE chain_id = $1`, chainID).
		Scan(&d.ChainID, &d.ChainName, &d.RunAt, &d.MaxInstances, &d.Timeout,
			&d.Live, &d.SelfDestruct, &d.ExclusiveExecution, &d.ClientName, &d.OnError)
	if err != nil {
		return ChainDetail{}, err
	}

	taskRows, err := pool.Query(ctx, `
		SELECT task_id, task_order, task_name, kind::text, command, run_as,
		       database_connection, ignore_error, autonomous, timeout
		FROM `+tbl(schema, "task")+` WHERE chain_id = $1 ORDER BY task_order, task_id`, chainID)
	if err != nil {
		return ChainDetail{}, err
	}
	d.Tasks = []Task{}
	for taskRows.Next() {
		var t Task
		t.Parameters = []Param{}
		if err := taskRows.Scan(&t.TaskID, &t.TaskOrder, &t.TaskName, &t.Kind, &t.Command,
			&t.RunAs, &t.DatabaseConnection, &t.IgnoreError, &t.Autonomous, &t.Timeout); err != nil {
			taskRows.Close()
			return ChainDetail{}, err
		}
		d.Tasks = append(d.Tasks, t)
	}
	taskRows.Close()
	if err := taskRows.Err(); err != nil {
		return ChainDetail{}, err
	}

	byID := make(map[int64]*Task, len(d.Tasks))
	for i := range d.Tasks {
		byID[d.Tasks[i].TaskID] = &d.Tasks[i]
	}

	paramRows, err := pool.Query(ctx, `
		SELECT p.task_id, p.order_id, p.value::text
		FROM `+tbl(schema, "parameter")+` p
		JOIN `+tbl(schema, "task")+` t ON t.task_id = p.task_id
		WHERE t.chain_id = $1 ORDER BY p.task_id, p.order_id`, chainID)
	if err != nil {
		return ChainDetail{}, err
	}
	defer paramRows.Close()
	for paramRows.Next() {
		var tid int64
		var p Param
		var val string
		if err := paramRows.Scan(&tid, &p.OrderID, &val); err != nil {
			return ChainDetail{}, err
		}
		p.Value = json.RawMessage(val)
		if t, ok := byID[tid]; ok {
			t.Parameters = append(t.Parameters, p)
		}
	}
	return d, paramRows.Err()
}
