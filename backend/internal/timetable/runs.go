package timetable

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run is one task execution from execution_log (output truncated for lists).
type Run struct {
	ChainID     *int64     `json:"chain_id"`
	TaskID      *int64     `json:"task_id"`
	Txid        int64      `json:"txid"`
	LastRun     time.Time  `json:"last_run"`
	Finished    *time.Time `json:"finished"`
	ReturnCode  *int       `json:"return_code"`
	IgnoreError *bool      `json:"ignore_error"`
	Kind        *string    `json:"kind"`
	Command     *string    `json:"command"`
	ClientName  string     `json:"client_name"`
	Output      *string    `json:"output"`
	DurationMs  *float64   `json:"duration_ms"`
	ChainName   *string    `json:"chain_name"` // which chain this execution belongs to
	TaskName    *string    `json:"task_name"`  // which step within the chain
	// Set only by cross-installation search.
	InstallationID   int64  `json:"installation_id,omitempty"`
	InstallationName string `json:"installation_name,omitempty"`
}

// GetExecution fetches one execution_log row by identity, with the FULL
// command and output (ListRuns truncates output for list views). Identity is
// (txid, chain_id?, task_id?) — the newest matching row wins. Used by the AI
// "explain this failure" feature so the model sees authoritative, real data.
func GetExecution(ctx context.Context, pool *pgxpool.Pool, schema string, chainID, taskID *int64, txid int64) (Run, error) {
	conds := []string{"el.txid = $1"}
	args := []any{txid}
	if chainID != nil {
		args = append(args, *chainID)
		conds = append(conds, "el.chain_id = $"+strconv.Itoa(len(args)))
	}
	if taskID != nil {
		args = append(args, *taskID)
		conds = append(conds, "el.task_id = $"+strconv.Itoa(len(args)))
	}
	q := `SELECT el.chain_id, el.task_id, el.txid, el.last_run, el.finished, el.returncode, el.ignore_error,
		       el.kind::text, el.command, el.client_name, el.output,
		       extract(epoch FROM (el.finished - el.last_run)) * 1000,
		       c.chain_name, t.task_name
		FROM ` + tbl(schema, "execution_log") + ` el
		LEFT JOIN ` + tbl(schema, "chain") + ` c ON c.chain_id = el.chain_id
		LEFT JOIN ` + tbl(schema, "task") + ` t ON t.task_id = el.task_id
		WHERE ` + strings.Join(conds, " AND ") + `
		ORDER BY el.last_run DESC LIMIT 1`
	var r Run
	err := pool.QueryRow(ctx, q, args...).Scan(&r.ChainID, &r.TaskID, &r.Txid, &r.LastRun, &r.Finished, &r.ReturnCode,
		&r.IgnoreError, &r.Kind, &r.Command, &r.ClientName, &r.Output, &r.DurationMs, &r.ChainName, &r.TaskName)
	return r, err
}

// RunFilter bounds and filters an execution_log query.
type RunFilter struct {
	Interval  string // Postgres interval, e.g. "24 hours"
	ChainID   *int64
	ChainName string // ILIKE match on the owning chain's name
	Client    string
	Status    string // "" | "ok" | "failed" | "running"
	Text      string // ILIKE match on command/output
	Limit     int
	Offset    int
}

// ListRuns returns recent task executions, newest first.
func ListRuns(ctx context.Context, pool *pgxpool.Pool, schema string, f RunFilter) ([]Run, error) {
	if f.Interval == "" {
		f.Interval = "24 hours"
	}
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}
	conds := []string{"el.last_run >= now() - $1::interval"}
	args := []any{f.Interval}
	if f.ChainID != nil {
		args = append(args, *f.ChainID)
		conds = append(conds, "el.chain_id = $"+strconv.Itoa(len(args)))
	}
	if f.ChainName != "" {
		args = append(args, "%"+f.ChainName+"%")
		conds = append(conds, "c.chain_name ILIKE $"+strconv.Itoa(len(args)))
	}
	if f.Client != "" {
		args = append(args, f.Client)
		conds = append(conds, "el.client_name = $"+strconv.Itoa(len(args)))
	}
	switch f.Status {
	case "ok":
		conds = append(conds, "el.returncode = 0")
	case "failed":
		conds = append(conds, "el.returncode <> 0")
	case "running":
		conds = append(conds, "el.finished IS NULL")
	}
	if f.Text != "" {
		args = append(args, "%"+f.Text+"%")
		idx := strconv.Itoa(len(args))
		conds = append(conds, "(el.command ILIKE $"+idx+" OR el.output ILIKE $"+idx+")")
	}
	args = append(args, f.Limit)
	limIdx := strconv.Itoa(len(args))
	args = append(args, f.Offset)
	offIdx := strconv.Itoa(len(args))

	// Join the owning chain and step so each execution shows what it belongs to.
	// el.last_run is indexed; the joins are PK lookups on the ≤500-row page.
	q := `SELECT el.chain_id, el.task_id, el.txid, el.last_run, el.finished, el.returncode, el.ignore_error,
		       el.kind::text, el.command, el.client_name, left(el.output, 300),
		       extract(epoch FROM (el.finished - el.last_run)) * 1000,
		       c.chain_name, t.task_name
		FROM ` + tbl(schema, "execution_log") + ` el
		LEFT JOIN ` + tbl(schema, "chain") + ` c ON c.chain_id = el.chain_id
		LEFT JOIN ` + tbl(schema, "task") + ` t ON t.task_id = el.task_id
		WHERE ` + strings.Join(conds, " AND ") + `
		ORDER BY el.last_run DESC LIMIT $` + limIdx + ` OFFSET $` + offIdx
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Run{}
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ChainID, &r.TaskID, &r.Txid, &r.LastRun, &r.Finished, &r.ReturnCode,
			&r.IgnoreError, &r.Kind, &r.Command, &r.ClientName, &r.Output, &r.DurationMs,
			&r.ChainName, &r.TaskName); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RunTask is one task execution within a single chain run.
type RunTask struct {
	TaskID      *int64     `json:"task_id"`
	TaskName    *string    `json:"task_name"`
	Kind        *string    `json:"kind"`
	ReturnCode  *int       `json:"return_code"`
	IgnoreError *bool      `json:"ignore_error"`
	LastRun     time.Time  `json:"last_run"`
	Finished    *time.Time `json:"finished"`
	DurationMs  *float64   `json:"duration_ms"`
}

// ChainRun is one execution of a whole chain — the task rows that share a txid,
// in task order.
type ChainRun struct {
	Txid     int64      `json:"txid"`
	Started  time.Time  `json:"started"`
	Finished *time.Time `json:"finished"`
	Tasks    []RunTask  `json:"tasks"`
}

// ChainRuns returns the most recent executions of one chain (grouped by txid)
// within the interval, each with its ordered task breakdown. Powers the
// run-history timeline and the flow graph. Newest run first.
func ChainRuns(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64, interval string, limit int) ([]ChainRun, error) {
	if interval == "" {
		interval = "7 days"
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	el := tbl(schema, "execution_log")
	q := `WITH recent AS (
		SELECT el.txid, min(el.last_run) AS started
		FROM ` + el + ` el
		WHERE el.chain_id = $1 AND el.last_run >= now() - $2::interval
		GROUP BY el.txid
		ORDER BY started DESC
		LIMIT $3
	)
	SELECT el.txid, r.started, el.task_id, t.task_name, el.kind::text, el.returncode, el.ignore_error,
	       el.last_run, el.finished, extract(epoch FROM (el.finished - el.last_run)) * 1000
	FROM ` + el + ` el
	JOIN recent r ON r.txid = el.txid
	LEFT JOIN ` + tbl(schema, "task") + ` t ON t.task_id = el.task_id
	WHERE el.chain_id = $1
	ORDER BY r.started DESC, t.task_order ASC NULLS LAST, el.last_run ASC`
	rows, err := pool.Query(ctx, q, chainID, interval, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []ChainRun{}
	idx := map[int64]int{}
	for rows.Next() {
		var txid int64
		var started time.Time
		var rt RunTask
		if err := rows.Scan(&txid, &started, &rt.TaskID, &rt.TaskName, &rt.Kind, &rt.ReturnCode,
			&rt.IgnoreError, &rt.LastRun, &rt.Finished, &rt.DurationMs); err != nil {
			return nil, err
		}
		i, ok := idx[txid]
		if !ok {
			out = append(out, ChainRun{Txid: txid, Started: started})
			i = len(out) - 1
			idx[txid] = i
		}
		run := &out[i]
		run.Tasks = append(run.Tasks, rt)
		if rt.Finished != nil && (run.Finished == nil || rt.Finished.After(*run.Finished)) {
			run.Finished = rt.Finished
		}
	}
	return out, rows.Err()
}

// Failure is a non-ignored failed task execution, for the alerting poller.
type Failure struct {
	ChainID    *int64
	ChainName  *string
	TaskName   *string
	Txid       int64
	ReturnCode *int
	LastRun    time.Time
}

// FailuresSince returns non-ignored failed task executions newer than `since`,
// oldest first so the alerter can advance its watermark deterministically.
func FailuresSince(ctx context.Context, pool *pgxpool.Pool, schema string, since time.Time, limit int) ([]Failure, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q := `SELECT el.chain_id, c.chain_name, t.task_name, el.txid, el.returncode, el.last_run
		FROM ` + tbl(schema, "execution_log") + ` el
		LEFT JOIN ` + tbl(schema, "chain") + ` c ON c.chain_id = el.chain_id
		LEFT JOIN ` + tbl(schema, "task") + ` t ON t.task_id = el.task_id
		WHERE el.returncode <> 0 AND el.ignore_error = false AND el.last_run > $1
		ORDER BY el.last_run ASC LIMIT $2`
	rows, err := pool.Query(ctx, q, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Failure{}
	for rows.Next() {
		var f Failure
		if err := rows.Scan(&f.ChainID, &f.ChainName, &f.TaskName, &f.Txid, &f.ReturnCode, &f.LastRun); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
