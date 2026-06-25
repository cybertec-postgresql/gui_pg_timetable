package control

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// User is a GUI account. The password hash is never included.
type User struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name,omitempty"`
	Role        string `json:"role"` // viewer | operator | admin
	Disabled    bool   `json:"disabled"`
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// CreateUser inserts a user with a bcrypt-hashed password and returns its id.
// The role must be one of viewer, operator, admin (enforced by the schema).
func (s *Store) CreateUser(ctx context.Context, email, displayName, role, password string) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}
	var id int64
	err = s.pool.QueryRow(ctx, `
		INSERT INTO timetable_gui.app_user (email, display_name, role, pw_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		normalizeEmail(email), nullStr(displayName), role, string(hash),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}
	return id, nil
}

// UserByEmail returns the user and its stored password hash, for authentication.
func (s *Store) UserByEmail(ctx context.Context, email string) (User, string, error) {
	var u User
	var hash string
	var display *string
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, display_name, role, disabled, COALESCE(pw_hash, '')
		FROM timetable_gui.app_user WHERE lower(email) = $1`,
		normalizeEmail(email),
	).Scan(&u.ID, &u.Email, &display, &u.Role, &u.Disabled, &hash)
	if err != nil {
		return User{}, "", err
	}
	if display != nil {
		u.DisplayName = *display
	}
	return u, hash, nil
}

// CountUsers returns the number of GUI accounts (0 triggers first-run setup).
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM timetable_gui.app_user`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

// ListUsers returns all GUI accounts ordered by email.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, email, coalesce(display_name,''), role, disabled
		FROM timetable_gui.app_user ORDER BY email`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role, &u.Disabled); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// SetUserRole changes a user's role (the schema CHECK enforces valid values).
func (s *Store) SetUserRole(ctx context.Context, id int64, role string) error {
	if _, err := s.pool.Exec(ctx, `UPDATE timetable_gui.app_user SET role=$2 WHERE id=$1`, id, role); err != nil {
		return fmt.Errorf("set role: %w", err)
	}
	return nil
}

// SetUserDisabled enables or disables a user account.
func (s *Store) SetUserDisabled(ctx context.Context, id int64, disabled bool) error {
	if _, err := s.pool.Exec(ctx, `UPDATE timetable_gui.app_user SET disabled=$2 WHERE id=$1`, id, disabled); err != nil {
		return fmt.Errorf("set disabled: %w", err)
	}
	return nil
}
