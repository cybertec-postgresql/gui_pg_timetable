package timetable

import (
	"testing"
	"time"
)

func TestNextRunsCron(t *testing.T) {
	from := time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC)
	times, kind, err := NextRuns("0 2 * * *", 3, from)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if kind != "cron" {
		t.Fatalf("kind = %q, want cron", kind)
	}
	if len(times) != 3 {
		t.Fatalf("len = %d, want 3", len(times))
	}
	if times[0].Day() != 23 || times[0].Hour() != 2 || times[0].Minute() != 0 {
		t.Fatalf("first run = %v, want 2026-06-23 02:00", times[0])
	}
	for i := 1; i < len(times); i++ {
		if !times[i].After(times[i-1]) {
			t.Fatalf("runs not strictly increasing: %v", times)
		}
	}
}

func TestNextRunsEvery(t *testing.T) {
	from := time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC)
	times, kind, err := NextRuns("@every 90 seconds", 2, from)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if kind != "every" {
		t.Fatalf("kind = %q, want every", kind)
	}
	if !times[0].Equal(from.Add(90*time.Second)) || !times[1].Equal(from.Add(180*time.Second)) {
		t.Fatalf("times = %v", times)
	}
}

func TestNextRunsRelativeAndOnDemand(t *testing.T) {
	from := time.Now().UTC()
	for _, c := range []struct{ expr, kind string }{
		{"@reboot", "reboot"},
		{"@after 5 minutes", "after"},
		{"", "ondemand"},
	} {
		times, kind, err := NextRuns(c.expr, 5, from)
		if err != nil {
			t.Fatalf("%q err: %v", c.expr, err)
		}
		if kind != c.kind {
			t.Fatalf("%q kind = %q, want %q", c.expr, kind, c.kind)
		}
		if len(times) != 0 {
			t.Fatalf("%q expected no wall-clock times, got %v", c.expr, times)
		}
	}
}

func TestNextRunsInvalid(t *testing.T) {
	if _, _, err := NextRuns("not a cron at all", 1, time.Now()); err == nil {
		t.Fatal("expected error for invalid cron")
	}
}

func TestParseEveryInterval(t *testing.T) {
	cases := map[string]time.Duration{
		"90 seconds": 90 * time.Second,
		"5 minutes":  5 * time.Minute,
		"2 hours":    2 * time.Hour,
		"1 day":      24 * time.Hour,
		"30m":        30 * time.Minute,
	}
	for in, want := range cases {
		got, err := parseEveryInterval(in)
		if err != nil {
			t.Fatalf("%q err: %v", in, err)
		}
		if got != want {
			t.Fatalf("%q = %v, want %v", in, got, want)
		}
	}
	if _, err := parseEveryInterval("bogus stuff"); err == nil {
		t.Fatal("expected error for bogus interval")
	}
}
