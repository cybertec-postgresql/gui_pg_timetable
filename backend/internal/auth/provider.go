// Package auth provides authentication and RBAC for pg_timetable Studio.
//
// Provider is the seam between the HTTP layer and the credential mechanism;
// Manager is the local (email + bcrypt + server-side session) implementation.
// An OIDC provider can later implement the same interface without touching
// handlers.
package auth

import (
	"context"
	"errors"
	"net/http"
)

// Role is a GUI authorization level.
type Role string

// Roles, in increasing privilege.
const (
	RoleViewer   Role = "viewer"
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

func (r Role) rank() int {
	switch r {
	case RoleAdmin:
		return 3
	case RoleOperator:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}

// AtLeast reports whether r is a known role meeting or exceeding min.
func (r Role) AtLeast(min Role) bool {
	return r.rank() > 0 && r.rank() >= min.rank()
}

// Max returns the higher-privilege of two roles (used to combine a user's
// global role with a per-installation grant).
func Max(a, b Role) Role {
	if b.rank() > a.rank() {
		return b
	}
	return a
}

// User is an authenticated GUI identity.
type User struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name,omitempty"`
	Role        Role   `json:"role"`
}

// Provider resolves the authenticated user for a request (e.g. from a session
// cookie). It is the swap point for local auth vs OIDC.
type Provider interface {
	Resolve(r *http.Request) (User, error)
}

// Errors returned by the auth layer.
var (
	ErrUnauthenticated    = errors.New("auth: not authenticated")
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrSetupClosed        = errors.New("auth: setup already completed")
	ErrTooManyAttempts    = errors.New("auth: too many failed attempts")
)

type ctxKey int

const userCtxKey ctxKey = 0

// WithUser stores u in ctx for downstream handlers.
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

// UserFrom returns the user previously stored by WithUser.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userCtxKey).(User)
	return u, ok
}
