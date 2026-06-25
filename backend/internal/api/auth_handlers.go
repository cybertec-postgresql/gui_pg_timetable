package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
)

func handleLogin(m *auth.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		u, err := m.Login(r.Context(), w, r, req.Email, req.Password)
		if err != nil {
			if errors.Is(err, auth.ErrInvalidCredentials) {
				writeErr(w, http.StatusUnauthorized, "invalid email or password")
				return
			}
			if errors.Is(err, auth.ErrTooManyAttempts) {
				writeErr(w, http.StatusTooManyRequests, "too many failed attempts; wait a minute and try again")
				return
			}
			writeErr(w, http.StatusInternalServerError, "login failed")
			return
		}
		writeJSON(w, http.StatusOK, u)
	}
}

func handleLogout(m *auth.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.Logout(r.Context(), w, r)
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleMe(p auth.Provider, aiEnabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := p.Resolve(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		// Merge the user with server capabilities the SPA needs at startup
		// (e.g. whether the AI assistant is configured) without coupling to
		// the concrete user type.
		b, _ := json.Marshal(u)
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			writeJSON(w, http.StatusOK, u)
			return
		}
		m["ai_enabled"] = aiEnabled
		writeJSON(w, http.StatusOK, m)
	}
}

// handleSetup creates the first admin while no users exist (first-run).
func handleSetup(m *auth.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Password    string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Email == "" || req.Password == "" {
			writeErr(w, http.StatusBadRequest, "email and password are required")
			return
		}
		u, err := m.Setup(r.Context(), w, r, req.Email, req.DisplayName, req.Password)
		if err != nil {
			if errors.Is(err, auth.ErrSetupClosed) {
				writeErr(w, http.StatusConflict, "setup already completed")
				return
			}
			writeErr(w, http.StatusInternalServerError, "setup failed")
			return
		}
		writeJSON(w, http.StatusCreated, u)
	}
}

// requireRole wraps h, requiring an authenticated user with at least min role.
// The resolved user is stored in the request context (auth.UserFrom).
func requireRole(p auth.Provider, min auth.Role, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := p.Resolve(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		if !u.Role.AtLeast(min) {
			writeErr(w, http.StatusForbidden, "insufficient role")
			return
		}
		h(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}

// requireInstRole authorizes installation-scoped routes by the caller's
// effective role on the installation in the {id} path segment: the higher of
// their global role and any per-installation grant. Grants only elevate.
func requireInstRole(p auth.Provider, store *control.Store, min auth.Role, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := p.Resolve(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		eff := u.Role
		if instID, err := pathInt(r, "id"); err == nil {
			if grants, err := store.GrantsForUser(r.Context(), u.ID); err == nil {
				if gr, ok := grants[instID]; ok {
					eff = auth.Max(eff, auth.Role(gr))
				}
			}
		}
		if !eff.AtLeast(min) {
			writeErr(w, http.StatusForbidden, "insufficient role")
			return
		}
		h(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}
