package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
)

func auditUser(r *http.Request, store *control.Store, targetID, action, summary string) {
	u, _ := auth.UserFrom(r.Context())
	_ = store.Audit(r.Context(), control.AuditEntry{
		UserID: &u.ID, UserEmail: u.Email,
		Action: action, TargetKind: "user", TargetID: targetID,
		Summary: summary, IP: auth.ClientIP(r),
	})
}

func validRole(role string) bool {
	switch auth.Role(role) {
	case auth.RoleViewer, auth.RoleOperator, auth.RoleAdmin:
		return true
	}
	return false
}

func handleUsersList(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := store.ListUsers(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list users failed")
			return
		}
		writeJSON(w, http.StatusOK, users)
	}
}

func handleUserCreate(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Role        string `json:"role"`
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
		if req.Role == "" {
			req.Role = string(auth.RoleViewer)
		}
		if !validRole(req.Role) {
			writeErr(w, http.StatusBadRequest, "role must be viewer, operator, or admin")
			return
		}
		id, err := store.CreateUser(r.Context(), req.Email, req.DisplayName, req.Role, req.Password)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "create failed: "+err.Error())
			return
		}
		auditUser(r, store, strconv.FormatInt(id, 10), "user.create", "created user "+req.Email+" ("+req.Role+")")
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func handleUserUpdate(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := pathInt(r, "uid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid user id")
			return
		}
		var req struct {
			Role     *string `json:"role"`
			Disabled *bool   `json:"disabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Role != nil {
			if !validRole(*req.Role) {
				writeErr(w, http.StatusBadRequest, "role must be viewer, operator, or admin")
				return
			}
			if err := store.SetUserRole(r.Context(), uid, *req.Role); err != nil {
				writeErr(w, http.StatusInternalServerError, "update role failed")
				return
			}
			auditUser(r, store, strconv.FormatInt(uid, 10), "user.update", "set role "+*req.Role)
		}
		if req.Disabled != nil {
			if err := store.SetUserDisabled(r.Context(), uid, *req.Disabled); err != nil {
				writeErr(w, http.StatusInternalServerError, "update disabled failed")
				return
			}
			state := "enabled"
			if *req.Disabled {
				state = "disabled"
				_, _ = store.DeleteUserSessions(r.Context(), uid) // revoke active sessions on disable
			}
			auditUser(r, store, strconv.FormatInt(uid, 10), "user.update", "account "+state)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

// handleUserLogout revokes all of a user's sessions (force sign-out).
func handleUserLogout(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := pathInt(r, "uid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid user id")
			return
		}
		n, err := store.DeleteUserSessions(r.Context(), uid)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "revoke failed")
			return
		}
		auditUser(r, store, strconv.FormatInt(uid, 10), "user.logout", "revoked sessions")
		writeJSON(w, http.StatusOK, map[string]any{"revoked": n})
	}
}
