package api

import (
	"net/http"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

func handleDoctor(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		cid, err := pathInt(r, "cid")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid chain id")
			return
		}
		d, err := timetable.Diagnose(r.Context(), pool, inst.SchemaName, cid)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "diagnose failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, d)
	}
}
