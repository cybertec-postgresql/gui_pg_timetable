package timetable

import (
	"context"
	"os"
	"testing"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

// harnessPool connects to the seeded dev harness. It skips unless PGTT_TEST_DSN
// is set AND the timetable schema has been seeded (run `make dev-up`).
func harnessPool(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	dsn := os.Getenv("PGTT_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGTT_TEST_DSN to run read-path integration tests")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	info, err := Introspect(ctx, pool, "timetable")
	if err != nil || !info.SchemaPresent {
		t.Skip("seeded timetable schema not present; run `make dev-up`")
	}
	return pool, ctx
}

func TestReadChains(t *testing.T) {
	pool, ctx := harnessPool(t)
	chains, _, err := ListChains(ctx, pool, "timetable", ChainFilter{Limit: 500})
	if err != nil {
		t.Fatalf("list chains: %v", err)
	}
	byName := map[string]ChainListItem{}
	for _, c := range chains {
		byName[c.ChainName] = c
	}
	for _, want := range []string{"heartbeat", "nightly-vacuum", "demo-etl"} {
		if _, ok := byName[want]; !ok {
			t.Fatalf("seeded chain %q not found", want)
		}
	}
	if byName["demo-etl"].TaskCount != 3 {
		t.Fatalf("demo-etl task_count = %d, want 3", byName["demo-etl"].TaskCount)
	}
}

func TestReadChainDetail(t *testing.T) {
	pool, ctx := harnessPool(t)
	chains, _, _ := ListChains(ctx, pool, "timetable", ChainFilter{Limit: 500})
	var id int64
	for _, c := range chains {
		if c.ChainName == "demo-etl" {
			id = c.ChainID
		}
	}
	if id == 0 {
		t.Skip("demo-etl not seeded")
	}
	d, err := ChainByID(ctx, pool, "timetable", id)
	if err != nil {
		t.Fatalf("chain detail: %v", err)
	}
	if len(d.Tasks) != 3 {
		t.Fatalf("tasks = %d, want 3", len(d.Tasks))
	}
	if d.Tasks[0].Kind != "BUILTIN" || d.Tasks[1].Kind != "SQL" {
		t.Fatalf("unexpected task kinds: %q, %q (want BUILTIN, SQL)", d.Tasks[0].Kind, d.Tasks[1].Kind)
	}
	if len(d.Tasks[0].Parameters) != 1 {
		t.Fatalf("announce parameters = %d, want 1", len(d.Tasks[0].Parameters))
	}
}

func TestReadOverviewAndLive(t *testing.T) {
	pool, ctx := harnessPool(t)
	o, err := GetOverview(ctx, pool, "timetable")
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if o.ChainsLive < 1 {
		t.Fatalf("expected >=1 live chain, got %d", o.ChainsLive)
	}
	if o.WorkersOnline < 1 {
		t.Fatalf("expected >=1 worker online, got %d", o.WorkersOnline)
	}
	live, err := LiveState(ctx, pool, "timetable")
	if err != nil {
		t.Fatalf("live: %v", err)
	}
	if len(live.Sessions) < 1 {
		t.Fatalf("expected >=1 active session, got %d", len(live.Sessions))
	}
}

func TestReadTasksByKind(t *testing.T) {
	pool, ctx := harnessPool(t)
	kinds, err := TasksByKind(ctx, pool, "timetable")
	if err != nil {
		t.Fatalf("tasks by kind: %v", err)
	}
	seen := map[string]int{}
	for _, k := range kinds {
		seen[k.Kind] = k.Count
	}
	if seen["SQL"] < 1 || seen["BUILTIN"] < 1 {
		t.Fatalf("expected SQL and BUILTIN tasks, got %v", seen)
	}
}

func TestReadRuns(t *testing.T) {
	pool, ctx := harnessPool(t)
	runs, err := ListRuns(ctx, pool, "timetable", RunFilter{Interval: "24 hours", Limit: 50})
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	for _, r := range runs {
		if r.ClientName == "" {
			t.Fatalf("run missing client_name: %+v", r)
		}
	}
}
