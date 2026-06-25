package api

import (
	"encoding/json"
	"net/http"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
)

func handleSavedSearchesList(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, _ := auth.UserFrom(r.Context())
		list, err := store.ListSavedSearches(r.Context(), u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list saved searches failed")
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func handleSavedSearchCreate(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, _ := auth.UserFrom(r.Context())
		var req struct {
			Name  string          `json:"name"`
			Query json.RawMessage `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" {
			writeErr(w, http.StatusBadRequest, "name is required")
			return
		}
		id, err := store.CreateSavedSearch(r.Context(), u.ID, req.Name, req.Query)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "create failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func handleSavedSearchDelete(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, _ := auth.UserFrom(r.Context())
		sid, err := pathInt(r, "sid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		ok, err := store.DeleteSavedSearch(r.Context(), u.ID, sid)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "delete failed")
			return
		}
		if !ok {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
