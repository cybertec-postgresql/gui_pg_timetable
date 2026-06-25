package timetable

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
)

// ValidateCron checks an expression against the target's own timetable.cron
// domain, so validation always matches that installation's pg_timetable version.
// A nil error means valid.
func ValidateCron(ctx context.Context, pool *pgxpool.Pool, schema, expr string) error {
	cronType := pgx.Identifier{schema, "cron"}.Sanitize()
	var out string
	return pool.QueryRow(ctx, "SELECT ($1::"+cronType+")::text", expr).Scan(&out)
}

// NextRuns estimates the next n fire times from `from`. It understands standard
// 5-field cron and @every; @after/@reboot/on-demand have no wall-clock schedule
// and return an empty slice with the corresponding kind. The result is an
// estimate for display — the worker remains authoritative.
func NextRuns(expr string, n int, from time.Time) (times []time.Time, kind string, err error) {
	expr = strings.TrimSpace(expr)
	switch {
	case expr == "":
		return nil, "ondemand", nil
	case expr == "@reboot":
		return nil, "reboot", nil
	case strings.HasPrefix(expr, "@after"):
		return nil, "after", nil
	case strings.HasPrefix(expr, "@every"):
		d, err := parseEveryInterval(strings.TrimPrefix(expr, "@every"))
		if err != nil {
			return nil, "every", err
		}
		t := from
		for i := 0; i < n; i++ {
			t = t.Add(d)
			times = append(times, t)
		}
		return times, "every", nil
	default:
		sched, err := cron.ParseStandard(expr)
		if err != nil {
			return nil, "cron", err
		}
		t := from
		for i := 0; i < n; i++ {
			t = sched.Next(t)
			times = append(times, t)
		}
		return times, "cron", nil
	}
}

// NextRunsWithin returns the fire times within [from, from+window], capped at
// maxN markers (capped reports whether the cap was hit). Non-wall-clock
// expressions return their kind and no times. For display only.
func NextRunsWithin(expr string, window time.Duration, maxN int, from time.Time) (times []time.Time, kind string, capped bool, err error) {
	expr = strings.TrimSpace(expr)
	deadline := from.Add(window)
	switch {
	case expr == "":
		return nil, "ondemand", false, nil
	case expr == "@reboot":
		return nil, "reboot", false, nil
	case strings.HasPrefix(expr, "@after"):
		return nil, "after", false, nil
	case strings.HasPrefix(expr, "@every"):
		d, err := parseEveryInterval(strings.TrimPrefix(expr, "@every"))
		if err != nil {
			return nil, "every", false, err
		}
		for t := from.Add(d); !t.After(deadline); t = t.Add(d) {
			if len(times) >= maxN {
				return times, "every", true, nil
			}
			times = append(times, t)
		}
		return times, "every", false, nil
	default:
		sched, err := cron.ParseStandard(expr)
		if err != nil {
			return nil, "cron", false, err
		}
		for t := sched.Next(from); !t.IsZero() && !t.After(deadline); t = sched.Next(t) {
			if len(times) >= maxN {
				return times, "cron", true, nil
			}
			times = append(times, t)
		}
		return times, "cron", false, nil
	}
}

// parseEveryInterval parses a pg_timetable @every interval such as
// "90 seconds", "5 minutes", "2 hours", "1 day", or a Go duration like "30m".
func parseEveryInterval(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if d, err := time.ParseDuration(strings.ReplaceAll(s, " ", "")); err == nil && d > 0 {
		return d, nil
	}
	fields := strings.Fields(s)
	var total time.Duration
	for i := 0; i+1 < len(fields); i += 2 {
		num, err := strconv.Atoi(fields[i])
		if err != nil {
			return 0, fmt.Errorf("invalid interval %q", s)
		}
		switch strings.TrimSuffix(strings.ToLower(fields[i+1]), "s") {
		case "second", "sec":
			total += time.Duration(num) * time.Second
		case "minute", "min":
			total += time.Duration(num) * time.Minute
		case "hour", "hr":
			total += time.Duration(num) * time.Hour
		case "day":
			total += time.Duration(num) * 24 * time.Hour
		default:
			return 0, fmt.Errorf("unknown interval unit %q", fields[i+1])
		}
	}
	if total <= 0 {
		return 0, fmt.Errorf("empty interval %q", s)
	}
	return total, nil
}
