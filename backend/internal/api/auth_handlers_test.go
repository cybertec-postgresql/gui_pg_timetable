package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/config"
)

type stubProvider struct {
	u   auth.User
	err error
}

func (s stubProvider) Resolve(*http.Request) (auth.User, error) { return s.u, s.err }

func TestRequireRole(t *testing.T) {
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	cases := []struct {
		name string
		prov stubProvider
		min  auth.Role
		want int
	}{
		{"unauthenticated", stubProvider{err: auth.ErrUnauthenticated}, auth.RoleViewer, http.StatusUnauthorized},
		{"insufficient", stubProvider{u: auth.User{Role: auth.RoleViewer}}, auth.RoleAdmin, http.StatusForbidden},
		{"allowed", stubProvider{u: auth.User{Role: auth.RoleAdmin}}, auth.RoleAdmin, http.StatusOK},
		{"operator meets viewer", stubProvider{u: auth.User{Role: auth.RoleOperator}}, auth.RoleViewer, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := requireRole(c.prov, c.min, ok)
			rec := httptest.NewRecorder()
			h(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}
}

func TestMeUnauthenticated(t *testing.T) {
	h := handleMe(stubProvider{err: auth.ErrUnauthenticated}, false)
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthRoutesUnavailableWithoutControlDB(t *testing.T) {
	h := NewRouter(config.Config{}, Deps{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}
