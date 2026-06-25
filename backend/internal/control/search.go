package control

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// AuditRow is one GUI-audit entry for search results.
type AuditRow struct {
	ID         int64     `json:"id"`
	TS         time.Time `json:"ts"`
	UserEmail  string    `json:"user_email,omitempty"`
	Action     string    `json:"action"`
	TargetKind string    `json:"target_kind,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	Summary    string    `json:"summary,omitempty"`
}

// SearchAudit searches timetable_gui.gui_audit, optionally scoped to one
// installation, time-bounded, with an ILIKE match on action/summary/email.
func (s *Store) SearchAudit(ctx context.Context, installationID *int64, interval, text string, limit int) ([]AuditRow, error) {
	if interval == "" {
		interval = "7 days"
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	conds := []string{"ts >= now() - $1::interval"}
	args := []any{interval}
	if installationID != nil {
		args = append(args, *installationID)
		conds = append(conds, "installation_id = $"+strconv.Itoa(len(args)))
	}
	if text != "" {
		args = append(args, "%"+text+"%")
		i := strconv.Itoa(len(args))
		conds = append(conds, "(action ILIKE $"+i+" OR coalesce(summary,'') ILIKE $"+i+" OR coalesce(user_email,'') ILIKE $"+i+")")
	}
	args = append(args, limit)
	lim := strconv.Itoa(len(args))

	q := `SELECT id, ts, coalesce(user_email,''), action, coalesce(target_kind,''), coalesce(target_id,''), coalesce(summary,'')
		FROM timetable_gui.gui_audit WHERE ` + strings.Join(conds, " AND ") + ` ORDER BY id DESC LIMIT $` + lim
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("search audit: %w", err)
	}
	defer rows.Close()

	out := []AuditRow{}
	for rows.Next() {
		var a AuditRow
		if err := rows.Scan(&a.ID, &a.TS, &a.UserEmail, &a.Action, &a.TargetKind, &a.TargetID, &a.Summary); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
