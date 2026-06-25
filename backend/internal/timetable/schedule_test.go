package timetable

import (
	"testing"
	"time"
)

func TestNextRunsWithin(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// hourly cron over 6h → 6 runs (01:00..06:00), not capped
	times, kind, capped, err := NextRunsWithin("0 * * * *", 6*time.Hour, 200, from)
	if err != nil || kind != "cron" || capped || len(times) != 6 {
		t.Fatalf("hourly: kind=%s capped=%v n=%d err=%v", kind, capped, len(times), err)
	}

	// @every 1 minute over 1h, cap 10 → capped at 10
	times, kind, capped, err = NextRunsWithin("@every 1 minute", time.Hour, 10, from)
	if err != nil || kind != "every" || !capped || len(times) != 10 {
		t.Fatalf("every-capped: kind=%s capped=%v n=%d err=%v", kind, capped, len(times), err)
	}

	// @every 1 minute over 5 minutes → exactly 5, not capped
	times, _, capped, _ = NextRunsWithin("@every 1 minute", 5*time.Minute, 200, from)
	if capped || len(times) != 5 {
		t.Fatalf("every-5: capped=%v n=%d", capped, len(times))
	}

	// on-demand and @reboot have no wall-clock times
	if _, kind, _, _ := NextRunsWithin("", time.Hour, 10, from); kind != "ondemand" {
		t.Fatalf("ondemand kind=%s", kind)
	}
	if ts, kind, _, _ := NextRunsWithin("@reboot", time.Hour, 10, from); kind != "reboot" || len(ts) != 0 {
		t.Fatalf("reboot kind=%s n=%d", kind, len(ts))
	}
}
