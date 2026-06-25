package timetable

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// RunChain asks a worker to start the chain now, via notify_chain_start.
func RunChain(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64, worker string) error {
	_, err := pool.Exec(ctx, "SELECT "+tbl(schema, "notify_chain_start")+"($1, $2)", chainID, nullable(worker))
	return err
}

// StopChain signals a worker to cancel a running chain, via notify_chain_stop.
func StopChain(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64, worker string) error {
	_, err := pool.Exec(ctx, "SELECT "+tbl(schema, "notify_chain_stop")+"($1, $2)", chainID, nullable(worker))
	return err
}

// SetChainLive toggles a chain's live flag (pause/resume). It reports whether a
// chain matched the id.
func SetChainLive(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64, live bool) (bool, error) {
	tag, err := pool.Exec(ctx, "UPDATE "+tbl(schema, "chain")+" SET live = $2 WHERE chain_id = $1", chainID, live)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ChainClientName returns the chain's routed worker name ("" if any/unset).
func ChainClientName(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64) (string, error) {
	var name *string
	err := pool.QueryRow(ctx, "SELECT client_name FROM "+tbl(schema, "chain")+" WHERE chain_id = $1", chainID).Scan(&name)
	if err != nil || name == nil {
		return "", err
	}
	return *name, nil
}

// OnlineWorkers lists distinct active worker names (from active_session).
func OnlineWorkers(ctx context.Context, pool *pgxpool.Pool, schema string) ([]string, error) {
	rows, err := pool.Query(ctx, "SELECT DISTINCT client_name FROM "+tbl(schema, "active_session")+" ORDER BY client_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
