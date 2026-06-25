package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

func handleInstallationsList(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.ListInstallations(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list installations failed")
			return
		}
		if list == nil {
			list = []control.Installation{}
		}
		// Annotate each installation with the caller's effective role
		// (global role elevated by any per-installation grant).
		if u, ok := auth.UserFrom(r.Context()); ok {
			grants, _ := store.GrantsForUser(r.Context(), u.ID)
			for i := range list {
				eff := u.Role
				if gr, ok := grants[list[i].ID]; ok {
					eff = auth.Max(eff, auth.Role(gr))
				}
				list[i].EffectiveRole = string(eff)
			}
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func handleInstallationCreate(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name              string   `json:"name"`
			Slug              string   `json:"slug"`
			Color             string   `json:"color"`
			Tags              []string `json:"tags"`
			DSN               string   `json:"dsn"`
			SchemaName        string   `json:"schema_name"`
			DefaultClientName string   `json:"default_client_name"`
			WorkerAPIURL      string   `json:"worker_api_url"`
			ReadOnly          bool     `json:"read_only"`
			IsProd            bool     `json:"is_prod"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" || req.DSN == "" {
			writeErr(w, http.StatusBadRequest, "name and dsn are required")
			return
		}
		if req.Slug == "" {
			req.Slug = slugify(req.Name)
		}

		// Validate the connection before persisting — never store an installation
		// we can't reach (a bad DSN would otherwise only fail later, silently).
		vctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		vpool, verr := db.NewPool(vctx, req.DSN)
		if verr != nil {
			writeErr(w, http.StatusBadRequest, "cannot connect to database: "+verr.Error())
			return
		}
		info, ierr := timetable.Introspect(vctx, vpool, req.SchemaName)
		vpool.Close()
		if ierr != nil {
			writeErr(w, http.StatusBadRequest, "cannot connect to database: "+ierr.Error())
			return
		}
		if !info.SchemaPresent {
			schema := req.SchemaName
			if schema == "" {
				schema = "timetable"
			}
			writeErr(w, http.StatusBadRequest, "connected, but the pg_timetable schema \""+schema+"\" was not found — check the schema name and that a worker has initialized this database")
			return
		}

		u, _ := auth.UserFrom(r.Context())
		id, err := store.CreateInstallation(r.Context(), control.NewInstallation{
			Name:              req.Name,
			Slug:              req.Slug,
			Color:             req.Color,
			Tags:              req.Tags,
			DSN:               req.DSN,
			SchemaName:        req.SchemaName,
			DefaultClientName: req.DefaultClientName,
			WorkerAPIURL:      req.WorkerAPIURL,
			ReadOnly:          req.ReadOnly,
			IsProd:            req.IsProd,
			CreatedBy:         &u.ID,
		})
		if err != nil {
			writeErr(w, http.StatusBadRequest, "create failed: "+err.Error())
			return
		}
		inst, err := store.GetInstallation(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "created but reload failed")
			return
		}
		audit(r, store, id, "installation.create", "registered "+inst.Name)
		writeJSON(w, http.StatusCreated, inst)
	}
}

func handleInstallationUpdate(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		var req struct {
			Name              *string   `json:"name"`
			Color             *string   `json:"color"`
			Tags              *[]string `json:"tags"`
			SchemaName        *string   `json:"schema_name"`
			DefaultClientName *string   `json:"default_client_name"`
			WorkerAPIURL      *string   `json:"worker_api_url"`
			ReadOnly          *bool     `json:"read_only"`
			IsProd            *bool     `json:"is_prod"`
			Enabled           *bool     `json:"enabled"`
			DSN               *string   `json:"dsn"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := store.UpdateInstallation(r.Context(), id, control.InstallationUpdate{
			Name: req.Name, Color: req.Color, Tags: req.Tags, SchemaName: req.SchemaName,
			DefaultClientName: req.DefaultClientName, WorkerAPIURL: req.WorkerAPIURL,
			ReadOnly: req.ReadOnly, IsProd: req.IsProd, Enabled: req.Enabled,
		}); err != nil {
			writeErr(w, http.StatusBadRequest, "update failed: "+err.Error())
			return
		}
		if req.DSN != nil && *req.DSN != "" {
			if err := store.UpdateInstallationDSN(r.Context(), id, *req.DSN); err != nil {
				writeErr(w, http.StatusBadRequest, "dsn update failed")
				return
			}
		}
		clients.Evict(id) // DSN/schema may have changed
		inst, err := store.GetInstallation(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		audit(r, store, id, "installation.update", "updated "+inst.Name)
		writeJSON(w, http.StatusOK, inst)
	}
}

func handleInstallationDelete(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		inst, _ := store.GetInstallation(r.Context(), id)
		if err := store.DeleteInstallation(r.Context(), id); err != nil {
			writeErr(w, http.StatusInternalServerError, "delete failed")
			return
		}
		clients.Evict(id)
		audit(r, store, id, "installation.delete", "deleted "+inst.Name)
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleInstallationTest(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		inst, err := store.GetInstallation(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		resp := map[string]any{"installation": inst}

		pool, err := clients.Pool(r.Context(), id)
		if err != nil {
			resp["ok"] = false
			resp["error"] = err.Error()
			writeJSON(w, http.StatusOK, resp)
			return
		}
		info, err := timetable.Introspect(r.Context(), pool, inst.SchemaName)
		if err != nil {
			resp["ok"] = false
			resp["error"] = err.Error()
			writeJSON(w, http.StatusOK, resp)
			return
		}
		resp["ok"] = info.SchemaPresent
		resp["schema"] = info
		resp["worker"] = timetable.ProbeWorker(r.Context(), inst.WorkerAPIURL)
		writeJSON(w, http.StatusOK, resp)
	}
}

// audit records a GUI action on an installation, best-effort.
func audit(r *http.Request, store *control.Store, id int64, action, summary string) {
	u, _ := auth.UserFrom(r.Context())
	_ = store.Audit(r.Context(), control.AuditEntry{
		UserID: &u.ID, UserEmail: u.Email, InstallationID: &id,
		Action: action, TargetKind: "installation",
		TargetID: strconv.FormatInt(id, 10), Summary: summary, IP: auth.ClientIP(r),
	})
}

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
