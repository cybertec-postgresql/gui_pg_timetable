package timetable

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Check is one diagnostic line.
type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"` // pass | warn | fail | info
	Detail string `json:"detail"`
}

// Diagnosis explains whether a chain is eligible to run and, if not, why.
type Diagnosis struct {
	ChainID   int64   `json:"chain_id"`
	ChainName string  `json:"chain_name"`
	Verdict   string  `json:"verdict"`
	OK        bool    `json:"ok"`
	Checks    []Check `json:"checks"`
}

// Diagnose walks the worker's eligibility chain for a chain: is it live, is a
// matching worker online, is concurrency free, is it blocked by an exclusive
// chain, and how did the last run end.
func Diagnose(ctx context.Context, pool *pgxpool.Pool, schema string, chainID int64) (Diagnosis, error) {
	var (
		name       string
		runAt      *string
		live       bool
		clientName *string
		maxInst    *int
		exclusive  bool
	)
	err := pool.QueryRow(ctx, "SELECT chain_name, run_at::text, live, client_name, max_instances, exclusive_execution FROM "+
		tbl(schema, "chain")+" WHERE chain_id=$1", chainID).
		Scan(&name, &runAt, &live, &clientName, &maxInst, &exclusive)
	if err != nil {
		return Diagnosis{}, fmt.Errorf("load chain: %w", err)
	}
	_ = exclusive // chain's own exclusivity isn't a blocker for itself

	workers, err := OnlineWorkers(ctx, pool, schema)
	if err != nil {
		return Diagnosis{}, err
	}
	online := map[string]bool{}
	for _, w := range workers {
		online[w] = true
	}

	var activeCount, exclusiveRunning int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM "+tbl(schema, "active_chain")+" WHERE chain_id=$1", chainID).Scan(&activeCount)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM "+tbl(schema, "active_chain")+" a JOIN "+tbl(schema, "chain")+
		" c ON c.chain_id=a.chain_id WHERE c.exclusive_execution AND a.chain_id<>$1", chainID).Scan(&exclusiveRunning)

	var lastRC *int
	var lastRun *time.Time
	_ = pool.QueryRow(ctx, "SELECT returncode, last_run FROM "+tbl(schema, "execution_log")+
		" WHERE chain_id=$1 ORDER BY last_run DESC LIMIT 1", chainID).Scan(&lastRC, &lastRun)

	d := Diagnosis{ChainID: chainID, ChainName: name}
	add := func(n, s, det string) { d.Checks = append(d.Checks, Check{Name: n, Status: s, Detail: det}) }

	if live {
		add("Chain is active", "pass", "live = true")
	} else {
		add("Chain is active", "fail", "live = false (paused)")
	}

	if runAt == nil || *runAt == "" {
		add("Schedule", "info", "on-demand — only runs when triggered")
	} else {
		add("Schedule", "info", *runAt)
	}

	workerOK := true
	switch {
	case clientName != nil && *clientName != "":
		if online[*clientName] {
			add("Matching worker online", "pass", "worker '"+*clientName+"' is connected")
		} else {
			workerOK = false
			add("Matching worker online", "fail", "routed to '"+*clientName+"', which is not online")
		}
	case len(workers) > 0:
		add("Matching worker online", "pass", fmt.Sprintf("%d worker(s) online; any may run it", len(workers)))
	default:
		workerOK = false
		add("Matching worker online", "fail", "no workers are online")
	}

	concurrencyOK := true
	if maxInst != nil {
		status := "pass"
		if activeCount >= *maxInst {
			status, concurrencyOK = "fail", false
		}
		add("Concurrency available", status, fmt.Sprintf("%d of max_instances=%d running", activeCount, *maxInst))
	} else {
		add("Concurrency available", "pass", "max_instances unlimited")
	}

	exclusiveOK := true
	if exclusiveRunning > 0 {
		exclusiveOK = false
		add("Not blocked by an exclusive chain", "warn", fmt.Sprintf("%d exclusive chain(s) running", exclusiveRunning))
	} else {
		add("Not blocked by an exclusive chain", "pass", "no exclusive chain active")
	}

	switch {
	case lastRC != nil && *lastRC != 0:
		add("Last run outcome", "warn", fmt.Sprintf("previous run failed (returncode %d)", *lastRC))
	case lastRun != nil:
		add("Last run outcome", "pass", "previous run succeeded")
	default:
		add("Last run outcome", "info", "never run")
	}

	switch {
	case !live:
		d.Verdict = "Paused — won't run until resumed."
	case !workerOK:
		d.Verdict = "No matching worker is online — the chain can't be picked up."
	case !concurrencyOK:
		d.Verdict = "Concurrency saturated — waiting for a free instance slot."
	case !exclusiveOK:
		d.Verdict = "An exclusive chain is running — paused until it finishes."
	case runAt == nil || *runAt == "":
		d.Verdict, d.OK = "On-demand — healthy; runs when triggered.", true
	default:
		d.Verdict, d.OK = "Healthy — eligible to run on schedule.", true
	}
	return d, nil
}
