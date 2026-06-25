package api

import (
	"fmt"
	"net/http"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

// handleChainExport returns a chain as a portable ChainSpec (JSON). Import is
// the existing POST /chains; clone is export-then-import in the client.
func handleChainExport(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		spec, err := timetable.ExportChain(r.Context(), pool, inst.SchemaName, cid)
		if err != nil {
			writeErr(w, http.StatusNotFound, "chain not found")
			return
		}
		if r.URL.Query().Get("format") == "sql" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", spec.ChainName+".sql"))
			_, _ = w.Write([]byte(timetable.ExportChainSQL(inst.SchemaName, spec)))
			return
		}
		writeJSON(w, http.StatusOK, spec)
	}
}
