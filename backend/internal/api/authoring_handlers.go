package api

import (
	"encoding/json"
	"net/http"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

func handleChainCreate(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		var spec timetable.ChainSpec
		if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if spec.ChainName == "" {
			writeErr(w, http.StatusBadRequest, "chain_name is required")
			return
		}
		id, err := timetable.CreateChain(r.Context(), pool, inst.SchemaName, spec)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "create failed: "+err.Error())
			return
		}
		auditChain(r, store, inst.ID, id, "chain.create", "created chain "+spec.ChainName)
		writeJSON(w, http.StatusCreated, map[string]any{"chain_id": id})
	}
}

func handleChainUpdate(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		var spec timetable.ChainSpec
		if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if spec.ChainName == "" {
			writeErr(w, http.StatusBadRequest, "chain_name is required")
			return
		}
		if err := timetable.UpdateChain(r.Context(), pool, inst.SchemaName, cid, spec); err != nil {
			writeErr(w, http.StatusBadRequest, "update failed: "+err.Error())
			return
		}
		auditChain(r, store, inst.ID, cid, "chain.update", "updated chain "+spec.ChainName)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func handleChainDelete(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		matched, err := timetable.DeleteChain(r.Context(), pool, inst.SchemaName, cid)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "delete failed: "+err.Error())
			return
		}
		if !matched {
			writeErr(w, http.StatusNotFound, "chain not found")
			return
		}
		auditChain(r, store, inst.ID, cid, "chain.delete", "deleted chain")
		w.WriteHeader(http.StatusNoContent)
	}
}
