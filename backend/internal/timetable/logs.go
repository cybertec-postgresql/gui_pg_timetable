package timetable

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// LogEntry is one row of timetable.log.
type LogEntry struct {
	TS          time.Time       `json:"ts"`
	Pid         int             `json:"pid"`
	LogLevel    string          `json:"log_level"`
	ClientName  *string         `json:"client_name"`
	Message     *string         `json:"message"`
	MessageData json.RawMessage `json:"message_data,omitempty"`
	// Set only by cross-installation search.
	InstallationID   int64  `json:"installation_id,omitempty"`
	InstallationName string `json:"installation_name,omitempty"`
}

// LogFilter bounds and filters a log query.
type LogFilter struct {
	Interval string
	Levels   []string
	Client   string
	Query    string
	Limit    int
	Offset   int
}

// ListLogs returns recent worker log entries, newest first.
func ListLogs(ctx context.Context, pool *pgxpool.Pool, schema string, f LogFilter) ([]LogEntry, error) {
	if f.Interval == "" {
		f.Interval = "24 hours"
	}
	if f.Limit <= 0 || f.Limit > 1000 {
		f.Limit = 200
	}
	conds := []string{"ts >= now() - $1::interval"}
	args := []any{f.Interval}
	if len(f.Levels) > 0 {
		args = append(args, f.Levels)
		conds = append(conds, "log_level::text = ANY($"+strconv.Itoa(len(args))+")")
	}
	if f.Client != "" {
		args = append(args, f.Client)
		conds = append(conds, "client_name = $"+strconv.Itoa(len(args)))
	}
	if f.Query != "" {
		args = append(args, "%"+f.Query+"%")
		conds = append(conds, "message ILIKE $"+strconv.Itoa(len(args)))
	}
	args = append(args, f.Limit)
	limIdx := strconv.Itoa(len(args))
	args = append(args, f.Offset)
	offIdx := strconv.Itoa(len(args))

	q := `SELECT ts, pid, log_level::text, client_name, message, message_data::text
		FROM ` + tbl(schema, "log") + `
		WHERE ` + strings.Join(conds, " AND ") + `
		ORDER BY ts DESC LIMIT $` + limIdx + ` OFFSET $` + offIdx
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []LogEntry{}
	for rows.Next() {
		var e LogEntry
		var md *string
		if err := rows.Scan(&e.TS, &e.Pid, &e.LogLevel, &e.ClientName, &e.Message, &md); err != nil {
			return nil, err
		}
		if md != nil {
			e.MessageData = json.RawMessage(*md)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
