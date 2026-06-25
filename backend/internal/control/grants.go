package control

import (
	"context"
	"fmt"
)

// Grant is a per-installation role for a user (elevates their global role).
type Grant struct {
	InstallationID   int64  `json:"installation_id"`
	InstallationName string `json:"installation_name,omitempty"`
	Role             string `json:"role"`
}

// GrantsForUser returns installation_id -> role for the user (for enforcement).
func (s *Store) GrantsForUser(ctx context.Context, userID int64) (map[int64]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT installation_id, role FROM timetable_gui.installation_grant WHERE user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("grants for user: %w", err)
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id int64
		var role string
		if err := rows.Scan(&id, &role); err != nil {
			return nil, err
		}
		out[id] = role
	}
	return out, rows.Err()
}

// ListGrants returns a user's grants with installation names (for the UI).
func (s *Store) ListGrants(ctx context.Context, userID int64) ([]Grant, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT g.installation_id, i.name, g.role
		FROM timetable_gui.installation_grant g
		JOIN timetable_gui.installation i ON i.id = g.installation_id
		WHERE g.user_id = $1
		ORDER BY i.name`, userID)
	if err != nil {
		return nil, fmt.Errorf("list grants: %w", err)
	}
	defer rows.Close()
	out := []Grant{}
	for rows.Next() {
		var g Grant
		if err := rows.Scan(&g.InstallationID, &g.InstallationName, &g.Role); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// SetGrant upserts a per-installation role for a user.
func (s *Store) SetGrant(ctx context.Context, userID, instID int64, role string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO timetable_gui.installation_grant (user_id, installation_id, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, installation_id) DO UPDATE SET role = EXCLUDED.role`,
		userID, instID, role)
	if err != nil {
		return fmt.Errorf("set grant: %w", err)
	}
	return nil
}

// DeleteGrant removes a per-installation grant (falls back to the global role).
func (s *Store) DeleteGrant(ctx context.Context, userID, instID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.installation_grant WHERE user_id = $1 AND installation_id = $2`, userID, instID)
	return err
}
