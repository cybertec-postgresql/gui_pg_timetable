// Package control provides access to the timetable_gui control schema: the
// registry of pg_timetable installations (with encrypted DSNs), the GUI users
// and RBAC, and the GUI audit log. It is the only schema Studio owns and
// bootstraps; it never touches a target installation's timetable schema.
package control

import (
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/crypto"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store reads and writes the timetable_gui control schema over the control pool.
type Store struct {
	pool *pgxpool.Pool
	key  []byte // AES-256 key for installation DSN encryption
}

// NewStore builds a Store over the control-database pool, deriving the DSN
// encryption key from secret.
func NewStore(pool *pgxpool.Pool, secret string) *Store {
	return &Store{pool: pool, key: crypto.DeriveKey(secret)}
}

// nullStr maps an empty string to a SQL NULL, otherwise the string itself.
func nullStr(v string) any {
	if v == "" {
		return nil
	}
	return v
}
