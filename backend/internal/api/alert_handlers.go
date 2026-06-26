package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/alerts"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
)

func handleAlertsList(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		list, err := store.ListAlerts(r.Context(), limit)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list alerts failed")
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func handleAlertChannelsList(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.ListAlertChannels(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list channels failed")
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func handleAlertChannelCreate(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name   string `json:"name"`
			Kind   string `json:"kind"`
			Target string `json:"target"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" || req.Target == "" {
			writeErr(w, http.StatusBadRequest, "name and target (URL) are required")
			return
		}
		c, err := store.CreateAlertChannel(r.Context(), req.Name, req.Kind, req.Target)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "create failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, c)
	}
}

func handleAlertChannelUpdate(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathInt(r, "cid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		var req struct {
			Enabled *bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Enabled != nil {
			if err := store.SetAlertChannelEnabled(r.Context(), id, *req.Enabled); err != nil {
				writeErr(w, http.StatusInternalServerError, "update failed")
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func handleAlertChannelDelete(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathInt(r, "cid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		ok, err := store.DeleteAlertChannel(r.Context(), id)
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

func handleAlertChannelTest(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathInt(r, "cid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		ch, err := store.GetAlertChannel(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		if err := alerts.TestChannel(ctx, ch); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}
