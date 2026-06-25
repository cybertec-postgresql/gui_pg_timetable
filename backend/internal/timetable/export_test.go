package timetable

import (
	"context"
	"testing"
)

func TestExportRoundTrip(t *testing.T) {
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
		t.Fatalf("export: %v", err)
	}
	if spec.ChainName != "demo-etl" || len(spec.Tasks) != 3 {
		t.Fatalf("export shape: name=%q tasks=%d", spec.ChainName, len(spec.Tasks))
	}

	// Round-trip: create a copy from the exported spec.
	_, _ = pool.Exec(ctx, "DELETE FROM timetable.chain WHERE chain_name='studio-export-copy'")
	spec.ChainName = "studio-export-copy"
	spec.Live = false
	nid, err := CreateChain(ctx, pool, "timetable", spec)
	if err != nil {
		t.Fatalf("create from export: %v", err)
	}
	t.Cleanup(func() { _, _ = DeleteChain(context.Background(), pool, "timetable", nid) })

	d, err := ChainByID(ctx, pool, "timetable", nid)
	if err != nil {
		t.Fatalf("read copy: %v", err)
	}
	if len(d.Tasks) != 3 || d.Tasks[0].Kind != "BUILTIN" || d.Tasks[1].Kind != "SQL" {
		t.Fatalf("round-trip mismatch: %+v", d.Tasks)
	}
}
