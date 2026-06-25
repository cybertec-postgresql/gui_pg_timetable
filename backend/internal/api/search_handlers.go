package api

import (
	"net/http"
	"sort"
	"strconv"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

// handleAudit searches the GUI audit log for an installation (control DB).
func handleAudit(store *control.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathInt(r, "id")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid installation id")
			return
		}
		q := r.URL.Query()
		limit := 200
		if v, err := strconv.Atoi(q.Get("limit")); err == nil {
			limit = v
		}
		rows, err := store.SearchAudit(r.Context(), &id, rangeInterval(q.Get("range")), q.Get("q"), limit)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "audit query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, rows)
	}
}

func searchLimit(q string) int {
	if v, err := strconv.Atoi(q); err == nil && v > 0 && v <= 1000 {
		return v
	}
	return 200
}

// handleSearchExecutions fans an execution search across every enabled
// installation, tagging each row with its origin. Installations that can't be
// reached or queried are skipped and reported (never silently dropped).
func handleSearchExecutions(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit := searchLimit(q.Get("limit"))
		f := timetable.RunFilter{Interval: rangeInterval(q.Get("range")), Status: q.Get("status"), Text: q.Get("q"), Limit: limit}
		insts, err := store.ListInstallations(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list installations failed")
			return
		}
		all := []timetable.Run{}
		skipped := []string{}
		for _, inst := range insts {
			if !inst.Enabled {
				continue
			}
			pool, err := clients.Pool(r.Context(), inst.ID)
			if err != nil {
				skipped = append(skipped, inst.Name)
				continue
			}
			runs, err := timetable.ListRuns(r.Context(), pool, inst.SchemaName, f)
			if err != nil {
				skipped = append(skipped, inst.Name)
				continue
			}
			for i := range runs {
				runs[i].InstallationID = inst.ID
				runs[i].InstallationName = inst.Name
			}
			all = append(all, runs...)
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].LastRun.After(all[j].LastRun) })
		if len(all) > limit {
			all = all[:limit]
		}
		writeJSON(w, http.StatusOK, map[string]any{"results": all, "skipped": skipped})
	}
}

// handleSearchLogs fans a worker-log search across every enabled installation.
func handleSearchLogs(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit := searchLimit(q.Get("limit"))
		f := timetable.LogFilter{Interval: rangeInterval(q.Get("range")), Levels: q["level"], Query: q.Get("q"), Limit: limit}
		insts, err := store.ListInstallations(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list installations failed")
			return
		}
		all := []timetable.LogEntry{}
		skipped := []string{}
		for _, inst := range insts {
			if !inst.Enabled {
				continue
			}
			pool, err := clients.Pool(r.Context(), inst.ID)
			if err != nil {
				skipped = append(skipped, inst.Name)
				continue
			}
			logs, err := timetable.ListLogs(r.Context(), pool, inst.SchemaName, f)
			if err != nil {
				skipped = append(skipped, inst.Name)
				continue
			}
			for i := range logs {
				logs[i].InstallationID = inst.ID
				logs[i].InstallationName = inst.Name
			}
			all = append(all, logs...)
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].TS.After(all[j].TS) })
		if len(all) > limit {
			all = all[:limit]
		}
		writeJSON(w, http.StatusOK, map[string]any{"results": all, "skipped": skipped})
	}
}
