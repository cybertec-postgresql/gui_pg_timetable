package timetable

import "testing"

func TestOpsPauseResume(t *testing.T) {
	pool, ctx := harnessPool(t)
	chains, _, err := ListChains(ctx, pool, "timetable", ChainFilter{Limit: 500})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var id int64
	for _, c := range chains {
		if c.ChainName == "demo-etl" {
			id = c.ChainID
		}
	}
	if id == 0 {
		t.Skip("demo-etl not seeded")
	}

	matched, err := SetChainLive(ctx, pool, "timetable", id, false)
	if err != nil || !matched {
		t.Fatalf("pause: matched=%v err=%v", matched, err)
	}
	d, _ := ChainByID(ctx, pool, "timetable", id)
	if d.Live {
		t.Fatal("expected paused (live=false)")
	}

	if _, err := SetChainLive(ctx, pool, "timetable", id, true); err != nil {
		t.Fatalf("resume: %v", err)
	}
	d, _ = ChainByID(ctx, pool, "timetable", id)
	if !d.Live {
		t.Fatal("expected live after resume")
	}
}

func TestOpsRunChain(t *testing.T) {
	pool, ctx := harnessPool(t)
	ws, err := OnlineWorkers(ctx, pool, "timetable")
	if err != nil {
		t.Fatalf("workers: %v", err)
	}
	if len(ws) == 0 {
		t.Skip("no worker online")
	}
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
	if err := RunChain(ctx, pool, "timetable", id, ws[0]); err != nil {
		t.Fatalf("run chain: %v", err)
	}
}

func TestSetChainLiveUnknown(t *testing.T) {
	pool, ctx := harnessPool(t)
	matched, err := SetChainLive(ctx, pool, "timetable", 999999999, false)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if matched {
		t.Fatal("expected no match for unknown chain id")
	}
}
