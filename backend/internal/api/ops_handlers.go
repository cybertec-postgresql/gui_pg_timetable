package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

func auditChain(r *http.Request, store *control.Store, instID, chainID int64, action, summary string) {
	u, _ := auth.UserFrom(r.Context())
	_ = store.Audit(r.Context(), control.AuditEntry{
		UserID: &u.ID, UserEmail: u.Email, InstallationID: &instID,
		Action: action, TargetKind: "chain", TargetID: strconv.FormatInt(chainID, 10),
		Summary: summary, IP: auth.ClientIP(r),
	})
}

func handleChainRun(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		var body struct {
			Worker string `json:"worker"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body) // body is optional

		worker := body.Worker
		if worker == "" {
			worker, _ = timetable.ChainClientName(r.Context(), pool, inst.SchemaName, cid)
		}
		if worker == "" {
			ws, _ := timetable.OnlineWorkers(r.Context(), pool, inst.SchemaName)
			if len(ws) == 0 {
				writeErr(w, http.StatusConflict, "no worker is online to run this chain")
				return
			}
			worker = ws[0]
		}
		if err := timetable.RunChain(r.Context(), pool, inst.SchemaName, cid, worker); err != nil {
			writeErr(w, http.StatusBadGateway, "run failed: "+err.Error())
			return
		}
		auditChain(r, store, inst.ID, cid, "chain.run", "ran chain on "+worker)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "worker": worker})
	}
}

func handleChainStop(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		var body struct {
			Worker string `json:"worker"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		worker := body.Worker
		if worker == "" {
			worker, _ = timetable.ChainClientName(r.Context(), pool, inst.SchemaName, cid)
		}
		if worker == "" {
			ws, _ := timetable.OnlineWorkers(r.Context(), pool, inst.SchemaName)
			if len(ws) > 0 {
				worker = ws[0]
			}
		}
		if err := timetable.StopChain(r.Context(), pool, inst.SchemaName, cid, worker); err != nil {
			writeErr(w, http.StatusBadGateway, "stop failed: "+err.Error())
			return
		}
		auditChain(r, store, inst.ID, cid, "chain.stop", "requested stop")
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func handleChainLive(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		var body struct {
			Live bool `json:"live"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		matched, err := timetable.SetChainLive(r.Context(), pool, inst.SchemaName, cid, body.Live)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "update failed: "+err.Error())
			return
		}
		if !matched {
			writeErr(w, http.StatusNotFound, "chain not found")
			return
		}
		action := "chain.resume"
		if !body.Live {
			action = "chain.pause"
		}
		auditChain(r, store, inst.ID, cid, action, action)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "live": body.Live})
	}
}
