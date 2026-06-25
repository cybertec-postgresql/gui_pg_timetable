package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
)

func handleUserGrants(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := pathInt(r, "uid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid user id")
			return
		}
		grants, err := store.ListGrants(r.Context(), uid)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list grants failed")
			return
		}
		writeJSON(w, http.StatusOK, grants)
	}
}

func handleSetGrant(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := pathInt(r, "uid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid user id")
			return
		}
		instID, err := pathInt(r, "instId")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid installation id")
			return
		}
		var req struct {
			Role string `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if !validRole(req.Role) {
			writeErr(w, http.StatusBadRequest, "role must be viewer, operator, or admin")
			return
		}
		if err := store.SetGrant(r.Context(), uid, instID, req.Role); err != nil {
			writeErr(w, http.StatusBadRequest, "set grant failed: "+err.Error())
			return
		}
		auditUser(r, store, strconv.FormatInt(uid, 10), "grant.set", "granted "+req.Role+" on installation "+strconv.FormatInt(instID, 10))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func handleDeleteGrant(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := pathInt(r, "uid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid user id")
			return
		}
		instID, err := pathInt(r, "instId")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid installation id")
			return
		}
		if err := store.DeleteGrant(r.Context(), uid, instID); err != nil {
			writeErr(w, http.StatusInternalServerError, "delete grant failed")
			return
		}
		auditUser(r, store, strconv.FormatInt(uid, 10), "grant.delete", "revoked grant on installation "+strconv.FormatInt(instID, 10))
		w.WriteHeader(http.StatusNoContent)
	}
}
