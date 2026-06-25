package timetable

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ChainSchedule is a chain's upcoming runs within a window, for the timeline.
type ChainSchedule struct {
	ChainID   int64       `json:"chain_id"`
	ChainName string      `json:"chain_name"`
	RunAt     string      `json:"run_at"`
	Live      bool        `json:"live"`
	Kind      string      `json:"kind"` // cron | every | after | reboot | ondemand
	NextRuns  []time.Time `json:"next_runs"`
	Capped    bool        `json:"capped"`
}

// Schedule returns every chain's upcoming runs within the window (capped at
// maxN markers per chain). Non-wall-clock chains (on-demand, @after, @reboot)
// come back with their kind and no times.
func Schedule(ctx context.Context, pool *pgxpool.Pool, schema string, window time.Duration, maxN int, from time.Time) ([]ChainSchedule, error) {
	// Chain table only — no execution_log/task joins — so the timeline scales to
	// thousands of chains regardless of execution-history size.
	rows, err := pool.Query(ctx, `SELECT chain_id, chain_name, run_at::text, live
		FROM `+tbl(schema, "chain")+` ORDER BY chain_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChainSchedule{}
	for rows.Next() {
		var (
			id    int64
			name  string
			runAt *string
			live  bool
		)
		if err := rows.Scan(&id, &name, &runAt, &live); err != nil {
			return nil, err
		}
		ra := ""
		if runAt != nil {
			ra = *runAt
		}
		times, kind, capped, _ := NextRunsWithin(ra, window, maxN, from)
		if times == nil {
			times = []time.Time{} // serialize as [] not null
		}
		out = append(out, ChainSchedule{
			ChainID: id, ChainName: name, RunAt: ra, Live: live,
			Kind: kind, NextRuns: times, Capped: capped,
		})
	}
	return out, rows.Err()
}
