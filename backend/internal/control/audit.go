package control

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
)

// AuditEntry records one GUI action in timetable_gui.gui_audit. This is the
// record of what Studio users did, distinct from pg_timetable's execution_log.
type AuditEntry struct {
	UserID         *int64
	UserEmail      string
	InstallationID *int64
	Action         string // e.g. "installation.create", "chain.run"
	TargetKind     string // "chain" | "task" | "installation" | "user"
	TargetID       string
	Summary        string
	Detail         any // marshaled to jsonb (before/after, parameters, ...)
	IP             string
}

// Audit inserts an audit row. A failure to audit is returned to the caller but
// should not, by itself, fail the user's action.
func (s *Store) Audit(ctx context.Context, e AuditEntry) error {
	var detail any
	if e.Detail != nil {
		b, err := json.Marshal(e.Detail)
		if err != nil {
			return fmt.Errorf("marshal audit detail: %w", err)
		}
		detail = string(b)
	}

	var ip any
	if e.IP != "" {
		if addr, err := netip.ParseAddr(e.IP); err == nil {
			ip = addr
		}
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO timetable_gui.gui_audit
			(user_id, user_email, installation_id, action, target_kind, target_id, summary, detail, ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)`,
		e.UserID, nullStr(e.UserEmail), e.InstallationID, e.Action,
		nullStr(e.TargetKind), nullStr(e.TargetID), nullStr(e.Summary), detail, ip,
	)
	if err != nil {
		return fmt.Errorf("insert audit: %w", err)
	}
	return nil
}
