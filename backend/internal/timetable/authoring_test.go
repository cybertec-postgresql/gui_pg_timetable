package timetable

import (
	"context"
	"encoding/json"
	"testing"
)

func sp(s string) *string { return &s }

func TestChainCreateUpdateDelete(t *testing.T) {
	pool, ctx := harnessPool(t)
	_, _ = pool.Exec(ctx, "DELETE FROM timetable.chain WHERE chain_name LIKE 'studio-test-%'")

	spec := ChainSpec{
		ChainName: "studio-test-chain",
		RunAt:     sp("@every 1 hour"),
		Live:      false,
		Tasks: []TaskSpec{
			{Kind: "SQL", Command: "SELECT 1", Parameters: []ParamSpec{{Value: json.RawMessage(`[1, 2]`)}}},
			{Kind: "BUILTIN", Command: "Log", IgnoreError: true, Parameters: []ParamSpec{{Value: json.RawMessage(`"hello"`)}}},
		},
	}
	id, err := CreateChain(ctx, pool, "timetable", spec)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _, _ = DeleteChain(context.Background(), pool, "timetable", id) })

	d, err := ChainByID(ctx, pool, "timetable", id)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if d.ChainName != "studio-test-chain" || len(d.Tasks) != 2 {
		t.Fatalf("unexpected chain: name=%q tasks=%d", d.ChainName, len(d.Tasks))
	}
	if d.Tasks[0].Kind != "SQL" || d.Tasks[1].Kind != "BUILTIN" {
		t.Fatalf("kinds: %q %q", d.Tasks[0].Kind, d.Tasks[1].Kind)
	}
	if len(d.Tasks[0].Parameters) != 1 || !d.Tasks[1].IgnoreError {
		t.Fatalf("params/flags wrong: %+v", d.Tasks)
	}
	if d.RunAt == nil || *d.RunAt != "@every 1 hour" {
		t.Fatalf("run_at = %v", d.RunAt)
	}

	spec2 := spec
	spec2.ChainName = "studio-test-renamed"
	spec2.Tasks = spec.Tasks[:1]
	if err := UpdateChain(ctx, pool, "timetable", id, spec2); err != nil {
		t.Fatalf("update: %v", err)
	}
	d2, _ := ChainByID(ctx, pool, "timetable", id)
	if d2.ChainName != "studio-test-renamed" || len(d2.Tasks) != 1 {
		t.Fatalf("after update: name=%q tasks=%d", d2.ChainName, len(d2.Tasks))
	}

	matched, err := DeleteChain(ctx, pool, "timetable", id)
	if err != nil || !matched {
		t.Fatalf("delete: matched=%v err=%v", matched, err)
	}
	if _, err := ChainByID(ctx, pool, "timetable", id); err == nil {
		t.Fatal("expected error reading deleted chain")
	}
}
