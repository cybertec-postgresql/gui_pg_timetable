package timetable

import (
	"context"
	"testing"
)

// TestExportChainSQL generates the SQL for a real chain, executes it against the
// harness, and confirms it recreates the chain — proving the generated script
// is runnable and faithful, not just plausible text.
func TestExportChainSQL(t *testing.T) {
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

	spec, err := ExportChain(ctx, pool, "timetable", id)
	if err != nil {
		t.Fatalf("export spec: %v", err)
	}
	spec.ChainName = "sql-export-test"
	spec.Live = false
	script := ExportChainSQL("timetable", spec)

	_, _ = pool.Exec(ctx, "DELETE FROM timetable.chain WHERE chain_name='sql-export-test'")
	if _, err := pool.Exec(ctx, script); err != nil {
		t.Fatalf("execute generated SQL: %v\n--- script ---\n%s", err, script)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM timetable.chain WHERE chain_name='sql-export-test'")
	})

	chains2, _, _ := ListChains(ctx, pool, "timetable", ChainFilter{Limit: 500})
	var nid int64
	for _, c := range chains2 {
		if c.ChainName == "sql-export-test" {
			nid = c.ChainID
		}
	}
	if nid == 0 {
		t.Fatal("generated SQL did not recreate the chain")
	}
	d, err := ChainByID(ctx, pool, "timetable", nid)
	if err != nil {
		t.Fatalf("read recreated chain: %v", err)
	}
	if len(d.Tasks) != 3 || d.Tasks[0].Kind != "BUILTIN" || d.Tasks[1].Kind != "SQL" {
		t.Fatalf("recreated chain mismatch: %+v", d.Tasks)
	}
	// the BUILTIN tasks carried a parameter each — confirm one round-tripped
	if len(d.Tasks[0].Parameters) == 0 {
		t.Fatalf("expected task 1 to keep its parameter, got none")
	}
}
