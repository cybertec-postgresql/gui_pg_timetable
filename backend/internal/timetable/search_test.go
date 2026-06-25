package timetable

import "testing"

func TestListRunsTextFilter(t *testing.T) {
	pool, ctx := harnessPool(t)
	none, err := ListRuns(ctx, pool, "timetable", RunFilter{Interval: "24 hours", Text: "zzz_nomatch_unlikely_xyz", Limit: 50})
	if err != nil {
		t.Fatalf("search runs: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("expected 0 matches for nonsense text, got %d", len(none))
	}
}
