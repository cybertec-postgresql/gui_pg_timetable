package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
	"github.com/jackc/pgx/v5/pgxpool"
)

func pathInt(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

// resolveInst resolves the installation and its connection pool, writing an
// error response and returning ok=false on failure.
func resolveInst(w http.ResponseWriter, r *http.Request, store *control.Store, clients *timetable.Clients) (control.Installation, *pgxpool.Pool, bool) {
	id, err := pathInt(r, "id")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid installation id")
		return control.Installation{}, nil, false
	}
	inst, err := store.GetInstallation(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "installation not found")
		return control.Installation{}, nil, false
	}
	pool, err := clients.Pool(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "cannot connect to installation: "+err.Error())
		return control.Installation{}, nil, false
	}
	return inst, pool, true
}

// rangeInterval maps a range query token to a Postgres interval string.
func rangeInterval(s string) string {
	switch s {
	case "7d":
		return "7 days"
	case "30d":
		return "30 days"
	case "90d":
		return "90 days"
	default:
		return "24 hours"
	}
}

func bucketArg(s string) string {
	if s == "day" {
		return "day"
	}
	return "hour"
}

func handleOverview(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		o, err := timetable.GetOverview(r.Context(), pool, inst.SchemaName)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, o)
	}
}

func handleChains(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		q := r.URL.Query()
		f := timetable.ChainFilter{Search: q.Get("q")}
		if v, err := strconv.Atoi(q.Get("limit")); err == nil {
			f.Limit = v
		}
		if v, err := strconv.Atoi(q.Get("offset")); err == nil {
			f.Offset = v
		}
		if f.Limit <= 0 || f.Limit > 500 {
			f.Limit = 50
		}
		list, total, err := timetable.ListChains(r.Context(), pool, inst.SchemaName, f)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"chains": list, "total": total, "limit": f.Limit, "offset": f.Offset})
	}
}

func handleChainDetail(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		d, err := timetable.ChainByID(r.Context(), pool, inst.SchemaName, cid)
		if err != nil {
			writeErr(w, http.StatusNotFound, "chain not found")
			return
		}
		writeJSON(w, http.StatusOK, d)
	}
}

// handleChainRuns returns recent executions of one chain, grouped by txid, with
// each run's task breakdown — for the run-history timeline and the flow graph.
func handleChainRuns(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		q := r.URL.Query()
		limit := 50
		if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
			limit = v
		}
		runs, err := timetable.ChainRuns(r.Context(), pool, inst.SchemaName, cid, rangeInterval(q.Get("range")), limit)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
	}
}

func handleNextRuns(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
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
		d, err := timetable.ChainByID(r.Context(), pool, inst.SchemaName, cid)
		if err != nil {
			writeErr(w, http.StatusNotFound, "chain not found")
			return
		}
		n := 5
		if v, err := strconv.Atoi(r.URL.Query().Get("n")); err == nil && v > 0 && v <= 50 {
			n = v
		}
		expr := ""
		if d.RunAt != nil {
			expr = *d.RunAt
		}
		times, kind, nErr := timetable.NextRuns(expr, n, time.Now().UTC())
		resp := map[string]any{"kind": kind, "expression": expr, "next_runs": times}
		if nErr != nil {
			resp["error"] = nErr.Error()
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func handleRuns(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		q := r.URL.Query()
		f := timetable.RunFilter{
			Interval:  rangeInterval(q.Get("range")),
			ChainName: q.Get("chain_name"),
			Client:    q.Get("client"),
			Status:    q.Get("status"),
			Text:      q.Get("q"),
		}
		if v, err := strconv.ParseInt(q.Get("chain"), 10, 64); err == nil {
			f.ChainID = &v
		}
		if v, err := strconv.Atoi(q.Get("limit")); err == nil {
			f.Limit = v
		}
		if v, err := strconv.Atoi(q.Get("offset")); err == nil {
			f.Offset = v
		}
		runs, err := timetable.ListRuns(r.Context(), pool, inst.SchemaName, f)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, runs)
	}
}

func handleLogs(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		q := r.URL.Query()
		f := timetable.LogFilter{
			Interval: rangeInterval(q.Get("range")),
			Levels:   q["level"],
			Client:   q.Get("client"),
			Query:    q.Get("q"),
		}
		if v, err := strconv.Atoi(q.Get("limit")); err == nil {
			f.Limit = v
		}
		if v, err := strconv.Atoi(q.Get("offset")); err == nil {
			f.Offset = v
		}
		logs, err := timetable.ListLogs(r.Context(), pool, inst.SchemaName, f)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, logs)
	}
}

func handleLive(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		live, err := timetable.LiveState(r.Context(), pool, inst.SchemaName)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, live)
	}
}

func handleAnalyticsExecutions(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		q := r.URL.Query()
		series, err := timetable.ExecutionsSeries(r.Context(), pool, inst.SchemaName, bucketArg(q.Get("bucket")), rangeInterval(q.Get("range")))
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, series)
	}
}

func handleAnalyticsTasks(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		out, err := timetable.TasksByKind(r.Context(), pool, inst.SchemaName)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func handleAnalyticsTopFailing(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		limit := 10
		if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil {
			limit = v
		}
		out, err := timetable.TopFailingChains(r.Context(), pool, inst.SchemaName, rangeInterval(r.URL.Query().Get("range")), limit)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "query failed: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func handleCronValidate(store *control.Store, clients *timetable.Clients) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inst, pool, ok := resolveInst(w, r, store, clients)
		if !ok {
			return
		}
		var req struct {
			Expr string `json:"expr"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		resp := map[string]any{"expression": req.Expr}
		if err := timetable.ValidateCron(r.Context(), pool, inst.SchemaName, req.Expr); err != nil {
			resp["valid"] = false
			resp["error"] = err.Error()
			writeJSON(w, http.StatusOK, resp)
			return
		}
		resp["valid"] = true
		times, kind, nErr := timetable.NextRuns(req.Expr, 5, time.Now().UTC())
		resp["kind"] = kind
		resp["next_runs"] = times
		if nErr != nil {
			resp["preview_error"] = nErr.Error()
		}
		writeJSON(w, http.StatusOK, resp)
	}
}
