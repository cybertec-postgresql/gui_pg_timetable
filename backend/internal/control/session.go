package control

import (
	"context"
	"fmt"
	"net/netip"
	"time"
)

// CreateSession stores a server-side session. tokenHash is the SHA-256 of the
// opaque cookie token (the token itself is never stored).
func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time, ip, userAgent string) error {
	var ipArg any
	if ip != "" {
		if addr, err := netip.ParseAddr(ip); err == nil {
			ipArg = addr
		}
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO timetable_gui.session (token_hash, user_id, expires_at, ip, user_agent)
		VALUES ($1, $2, $3, $4, $5)`,
		tokenHash, userID, expiresAt, ipArg, nullStr(userAgent),
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

// SessionUser returns the user for a live (non-expired) session whose account
// is not disabled. It errors when no such session exists.
func (s *Store) SessionUser(ctx context.Context, tokenHash []byte) (User, error) {
	var u User
	var display *string
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.display_name, u.role, u.disabled
		FROM timetable_gui.session s
		JOIN timetable_gui.app_user u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND NOT u.disabled`,
		tokenHash,
	).Scan(&u.ID, &u.Email, &display, &u.Role, &u.Disabled)
	if err != nil {
		return User{}, err
	}
	if display != nil {
		u.DisplayName = *display
	}
	return u, nil
}

// DeleteSession removes a session (logout).
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.session WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteUserSessions revokes all of a user's sessions; returns the count removed.
func (s *Store) DeleteUserSessions(ctx context.Context, userID int64) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.session WHERE user_id = $1`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// DeleteExpiredSessions purges expired sessions and returns the count removed.
func (s *Store) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.session WHERE expires_at <= now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
