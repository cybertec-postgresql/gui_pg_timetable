package timetable

import "testing"

func TestDiagnose(t *testing.T) {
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
	if _, err := SetChainLive(ctx, pool, "timetable", id, true); err != nil {
		t.Fatalf("ensure live: %v", err)
	}

	d, err := Diagnose(ctx, pool, "timetable", id)
	if err != nil {
		t.Fatalf("diagnose: %v", err)
	}
	if d.ChainName != "demo-etl" || d.Verdict == "" || len(d.Checks) < 6 {
		t.Fatalf("unexpected diagnosis: %+v", d)
	}
	// "live=true" must pass.
	for _, c := range d.Checks {
		if c.Name == "Chain is active" && c.Status != "pass" {
			t.Fatalf("live check = %q, want pass", c.Status)
		}
	}
	// If a worker is online, the chain should be eligible.
	if ws, _ := OnlineWorkers(ctx, pool, "timetable"); len(ws) > 0 && !d.OK {
		t.Fatalf("worker online but not OK: %q", d.Verdict)
	}

	// Paused chains must be diagnosed as not-OK with a paused verdict.
	if _, err := SetChainLive(ctx, pool, "timetable", id, false); err != nil {
		t.Fatalf("pause: %v", err)
	}
	dp, err := Diagnose(ctx, pool, "timetable", id)
	if err != nil {
		t.Fatalf("diagnose paused: %v", err)
	}
	if dp.OK {
		t.Fatal("paused chain should not be OK")
	}
	_, _ = SetChainLive(ctx, pool, "timetable", id, true) // restore
}
