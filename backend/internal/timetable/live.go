package timetable

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Session is an active worker session (active_session).
type Session struct {
	ClientPID  int64     `json:"client_pid"`
	ServerPID  int64     `json:"server_pid"`
	ClientName string    `json:"client_name"`
	StartedAt  time.Time `json:"started_at"`
}

// ActiveChain is a chain currently executing (active_chain).
type ActiveChain struct {
	ChainID    int64     `json:"chain_id"`
	ChainName  *string   `json:"chain_name"`
	ClientName string    `json:"client_name"`
	StartedAt  time.Time `json:"started_at"`
}

// Live is the current activity snapshot.
type Live struct {
	Sessions     []Session     `json:"sessions"`
	ActiveChains []ActiveChain `json:"active_chains"`
}

// LiveState reads active workers and currently-running chains.
func LiveState(ctx context.Context, pool *pgxpool.Pool, schema string) (Live, error) {
	live := Live{Sessions: []Session{}, ActiveChains: []ActiveChain{}}

	sRows, err := pool.Query(ctx, `SELECT client_pid, server_pid, client_name, started_at
		FROM `+tbl(schema, "active_session")+` ORDER BY started_at`)
	if err != nil {
		return live, err
	}
	for sRows.Next() {
		var s Session
		if err := sRows.Scan(&s.ClientPID, &s.ServerPID, &s.ClientName, &s.StartedAt); err != nil {
			sRows.Close()
			return live, err
		}
		live.Sessions = append(live.Sessions, s)
	}
	sRows.Close()
	if err := sRows.Err(); err != nil {
		return live, err
	}

	aRows, err := pool.Query(ctx, `SELECT a.chain_id, c.chain_name, a.client_name, a.started_at
		FROM `+tbl(schema, "active_chain")+` a
		LEFT JOIN `+tbl(schema, "chain")+` c ON c.chain_id = a.chain_id
		ORDER BY a.started_at`)
	if err != nil {
		return live, err
	}
	defer aRows.Close()
	for aRows.Next() {
		var a ActiveChain
		if err := aRows.Scan(&a.ChainID, &a.ChainName, &a.ClientName, &a.StartedAt); err != nil {
			return live, err
		}
		live.ActiveChains = append(live.ActiveChains, a)
	}
	return live, aRows.Err()
}
