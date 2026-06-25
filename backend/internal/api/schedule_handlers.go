package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

// handleSchedule returns each chain's upcoming runs within ?hours (default 24,
// clamped 1..168), capped at 200 markers per chain.
func handleSchedule(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		hours := 24
		if h := r.URL.Query().Get("hours"); h != "" {
			if v, err := strconv.Atoi(h); err == nil && v >= 1 && v <= 168 {
				hours = v
			}
		}
		sched, err := timetable.Schedule(r.Context(), pool, inst.SchemaName, time.Duration(hours)*time.Hour, 200, time.Now())
		if err != nil {
			writeErr(w, http.StatusBadGateway, "schedule failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"hours": hours, "chains": sched})
	}
}
