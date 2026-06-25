package timetable

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Overview is the dashboard KPI roll-up for one installation.
type Overview struct {
	ChainsLive     int `json:"chains_live"`
	ChainsPaused   int `json:"chains_paused"`
	ChainsOnDemand int `json:"chains_on_demand"`
	Runs           int `json:"runs_24h"`
	Failures       int `json:"failures_24h"`
	WorkersOnline  int `json:"workers_online"`
}

// GetOverview computes the dashboard KPIs.
func GetOverview(ctx context.Context, pool *pgxpool.Pool, schema string) (Overview, error) {
	var o Overview
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE live),
		       count(*) FILTER (WHERE NOT live),
		       count(*) FILTER (WHERE run_at IS NULL)
		FROM `+tbl(schema, "chain")).Scan(&o.ChainsLive, &o.ChainsPaused, &o.ChainsOnDemand); err != nil {
		return o, err
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE returncode <> 0)
		FROM `+tbl(schema, "execution_log")+`
		WHERE last_run >= now() - interval '24 hours'`).Scan(&o.Runs, &o.Failures); err != nil {
		return o, err
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM `+tbl(schema, "active_session")).Scan(&o.WorkersOnline); err != nil {
		return o, err
	}
	return o, nil
}

// ExecBucket is one time bucket of execution outcomes.
type ExecBucket struct {
	Bucket  time.Time `json:"bucket"`
	OK      int       `json:"ok"`
	Failed  int       `json:"failed"`
	Running int       `json:"running"`
}

// ExecutionsSeries returns execution counts per bucket ("hour" or "day") over
// the given Postgres interval.
func ExecutionsSeries(ctx context.Context, pool *pgxpool.Pool, schema, bucket, interval string) ([]ExecBucket, error) {
	// generate_series yields every bucket in the window (zero-filled), so the
	// chart shows a continuous, truthful timeline rather than only the buckets
	// that happened to have executions.
	rows, err := pool.Query(ctx, `
		WITH buckets AS (
			SELECT generate_series(
				date_trunc($1, now() - $2::interval),
				date_trunc($1, now()),
				('1 ' || $1)::interval
			) AS b
		)
		SELECT b.b,
		       count(el.txid) FILTER (WHERE el.returncode = 0),
		       count(el.txid) FILTER (WHERE el.returncode <> 0),
		       count(el.txid) FILTER (WHERE el.finished IS NULL)
		FROM buckets b
		LEFT JOIN `+tbl(schema, "execution_log")+` el
		       ON el.last_run >= now() - $2::interval
		      AND date_trunc($1, el.last_run) = b.b
		GROUP BY b.b ORDER BY b.b`, bucket, interval)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExecBucket{}
	for rows.Next() {
		var e ExecBucket
		if err := rows.Scan(&e.Bucket, &e.OK, &e.Failed, &e.Running); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// KindCount is a count of tasks for one command kind.
type KindCount struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

// TasksByKind returns the task count per kind (SQL / PROGRAM / BUILTIN).
func TasksByKind(ctx context.Context, pool *pgxpool.Pool, schema string) ([]KindCount, error) {
	rows, err := pool.Query(ctx, `SELECT kind::text, count(*) FROM `+tbl(schema, "task")+` GROUP BY kind ORDER BY 2 DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []KindCount{}
	for rows.Next() {
		var k KindCount
		if err := rows.Scan(&k.Kind, &k.Count); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// FailingChain ranks a chain by failures over a window.
type FailingChain struct {
	ChainID  int64  `json:"chain_id"`
	Name     string `json:"name"`
	Failures int    `json:"failures"`
	Total    int    `json:"total"`
}

// TopFailingChains ranks chains by failure count over the given interval.
func TopFailingChains(ctx context.Context, pool *pgxpool.Pool, schema, interval string, limit int) ([]FailingChain, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	rows, err := pool.Query(ctx, `
		SELECT el.chain_id,
		       coalesce(c.chain_name, '#' || coalesce(el.chain_id::text, '?')),
		       count(*) FILTER (WHERE el.returncode <> 0), count(*)
		FROM `+tbl(schema, "execution_log")+` el
		LEFT JOIN `+tbl(schema, "chain")+` c ON c.chain_id = el.chain_id
		WHERE el.last_run >= now() - $1::interval
		GROUP BY el.chain_id, c.chain_name
		HAVING count(*) FILTER (WHERE el.returncode <> 0) > 0
		ORDER BY 3 DESC LIMIT $2`, interval, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FailingChain{}
	for rows.Next() {
		var fc FailingChain
		var cid *int64
		if err := rows.Scan(&cid, &fc.Name, &fc.Failures, &fc.Total); err != nil {
			return nil, err
		}
		if cid != nil {
			fc.ChainID = *cid
		}
		out = append(out, fc)
	}
	return out, rows.Err()
}
