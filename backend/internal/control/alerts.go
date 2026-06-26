package control

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// AlertChannel is a delivery target for failure notifications.
type AlertChannel struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"` // "webhook" | "slack"
	Target    string    `json:"target"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

// Alert is one fired failure notification (the in-app feed).
type Alert struct {
	ID               int64     `json:"id"`
	InstallationID   int64     `json:"installation_id"`
	InstallationName string    `json:"installation_name,omitempty"`
	ChainID          *int64    `json:"chain_id"`
	ChainName        *string   `json:"chain_name"`
	TaskName         *string   `json:"task_name"`
	Txid             *int64    `json:"txid"`
	ReturnCode       *int      `json:"return_code"`
	OccurredAt       time.Time `json:"occurred_at"`
	Message          string    `json:"message"`
	Delivered        bool      `json:"delivered"`
	CreatedAt        time.Time `json:"created_at"`
}

func scanChannels(rows pgx.Rows) ([]AlertChannel, error) {
	defer rows.Close()
	out := []AlertChannel{}
	for rows.Next() {
		var c AlertChannel
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &c.Target, &c.Enabled, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListAlertChannels returns all configured channels.
func (s *Store) ListAlertChannels(ctx context.Context) ([]AlertChannel, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, kind, target, enabled, created_at
		FROM timetable_gui.alert_channel ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list alert channels: %w", err)
	}
	return scanChannels(rows)
}

// EnabledAlertChannels returns only the enabled channels (used by the poller).
func (s *Store) EnabledAlertChannels(ctx context.Context) ([]AlertChannel, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, kind, target, enabled, created_at
		FROM timetable_gui.alert_channel WHERE enabled ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list enabled channels: %w", err)
	}
	return scanChannels(rows)
}

// CreateAlertChannel adds a channel.
func (s *Store) CreateAlertChannel(ctx context.Context, name, kind, target string) (AlertChannel, error) {
	if kind != "slack" {
		kind = "webhook"
	}
	var c AlertChannel
	err := s.pool.QueryRow(ctx, `INSERT INTO timetable_gui.alert_channel (name, kind, target)
		VALUES ($1, $2, $3) RETURNING id, name, kind, target, enabled, created_at`,
		name, kind, target).Scan(&c.ID, &c.Name, &c.Kind, &c.Target, &c.Enabled, &c.CreatedAt)
	if err != nil {
		return c, fmt.Errorf("create alert channel: %w", err)
	}
	return c, nil
}

// SetAlertChannelEnabled toggles a channel.
func (s *Store) SetAlertChannelEnabled(ctx context.Context, id int64, enabled bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE timetable_gui.alert_channel SET enabled = $2 WHERE id = $1`, id, enabled)
	return err
}

// DeleteAlertChannel removes a channel; ok reports a match.
func (s *Store) DeleteAlertChannel(ctx context.Context, id int64) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.alert_channel WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// GetAlertChannel fetches one channel.
func (s *Store) GetAlertChannel(ctx context.Context, id int64) (AlertChannel, error) {
	var c AlertChannel
	err := s.pool.QueryRow(ctx, `SELECT id, name, kind, target, enabled, created_at
		FROM timetable_gui.alert_channel WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.Kind, &c.Target, &c.Enabled, &c.CreatedAt)
	return c, err
}

// ListAlerts returns the most recent fired alerts, newest first.
func (s *Store) ListAlerts(ctx context.Context, limit int) ([]Alert, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `SELECT a.id, a.installation_id, i.name, a.chain_id, a.chain_name, a.task_name,
			a.txid, a.return_code, a.occurred_at, a.message, a.delivered, a.created_at
		FROM timetable_gui.alert a
		LEFT JOIN timetable_gui.installation i ON i.id = a.installation_id
		ORDER BY a.created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()
	out := []Alert{}
	for rows.Next() {
		var a Alert
		var instName *string
		if err := rows.Scan(&a.ID, &a.InstallationID, &instName, &a.ChainID, &a.ChainName, &a.TaskName,
			&a.Txid, &a.ReturnCode, &a.OccurredAt, &a.Message, &a.Delivered, &a.CreatedAt); err != nil {
			return nil, err
		}
		if instName != nil {
			a.InstallationName = *instName
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// InsertAlert records a fired alert.
func (s *Store) InsertAlert(ctx context.Context, a Alert) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO timetable_gui.alert
		(installation_id, chain_id, chain_name, task_name, txid, return_code, occurred_at, message, delivered)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		a.InstallationID, a.ChainID, a.ChainName, a.TaskName, a.Txid, a.ReturnCode, a.OccurredAt, a.Message, a.Delivered)
	return err
}

// AlertWatermark returns the last-alerted timestamp for an installation; ok is
// false when none exists yet.
func (s *Store) AlertWatermark(ctx context.Context, instID int64) (time.Time, bool, error) {
	var t time.Time
	err := s.pool.QueryRow(ctx, `SELECT last_seen FROM timetable_gui.alert_state WHERE installation_id = $1`, instID).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	return t, err == nil, err
}

// SetAlertWatermark upserts the watermark for an installation.
func (s *Store) SetAlertWatermark(ctx context.Context, instID int64, t time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO timetable_gui.alert_state (installation_id, last_seen)
		VALUES ($1, $2) ON CONFLICT (installation_id) DO UPDATE SET last_seen = EXCLUDED.last_seen`, instID, t)
	return err
}
