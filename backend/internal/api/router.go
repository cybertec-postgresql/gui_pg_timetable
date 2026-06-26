// Package api wires the HTTP routes and handlers for pg_timetable Studio.
package api

import (
	"net/http"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/config"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/llm"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/web"
)

// Version is the build version, overridable via -ldflags "-X .../api.Version=...".
var Version = "0.0.0-dev"

// Deps holds the wired dependencies for the API. When Auth is nil (no control
// database configured) the whole /api surface reports 503.
type Deps struct {
	Auth    *auth.Manager
	Store   *control.Store
	Clients *timetable.Clients
	LLM     *llm.Client
}

// NewRouter builds the HTTP handler for the server.
func NewRouter(cfg config.Config, deps Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"service": "pgtt_gui",
			"version": Version,
		})
	})

	if deps.Auth != nil {
		mgr := deps.Auth
		mux.HandleFunc("POST /api/auth/setup", handleSetup(mgr))
		mux.HandleFunc("POST /api/auth/login", handleLogin(mgr))
		mux.HandleFunc("POST /api/auth/logout", handleLogout(mgr))
		mux.HandleFunc("GET /api/me", handleMe(mgr, deps.LLM.Enabled()))

		mux.HandleFunc("GET /api/installations", requireRole(mgr, auth.RoleViewer, handleInstallationsList(deps.Store)))
		mux.HandleFunc("POST /api/installations", requireRole(mgr, auth.RoleAdmin, handleInstallationCreate(deps.Store)))
		mux.HandleFunc("PATCH /api/installations/{id}", requireRole(mgr, auth.RoleAdmin, handleInstallationUpdate(deps.Store, deps.Clients)))
		mux.HandleFunc("DELETE /api/installations/{id}", requireRole(mgr, auth.RoleAdmin, handleInstallationDelete(deps.Store, deps.Clients)))
		mux.HandleFunc("POST /api/installations/{id}/test", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleInstallationTest(deps.Store, deps.Clients)))

		// Read path (I-4): chains, runs, logs, live, analytics, cron — viewer+ (grant-aware).
		mux.HandleFunc("GET /api/installations/{id}/overview", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleOverview(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/chains", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleChains(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/chains/{cid}", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleChainDetail(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/chains/{cid}/next-runs", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleNextRuns(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/chains/{cid}/doctor", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleDoctor(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/chains/{cid}/export", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleChainExport(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/chains/{cid}/runs", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleChainRuns(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/runs", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleRuns(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/logs", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleLogs(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/live", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleLive(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/schedule", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleSchedule(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/analytics/executions", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleAnalyticsExecutions(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/analytics/tasks", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleAnalyticsTasks(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/analytics/top-failing", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleAnalyticsTopFailing(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/installations/{id}/audit", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleAudit(deps.Store)))
		mux.HandleFunc("POST /api/installations/{id}/cron/validate", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleCronValidate(deps.Store, deps.Clients)))

			// AI assistant (I-13): explain a failed execution — viewer+ (grant-aware).
			mux.HandleFunc("POST /api/installations/{id}/ai/explain-run", requireInstRole(mgr, deps.Store, auth.RoleViewer, handleExplainRun(deps.Store, deps.Clients, deps.LLM)))

		// Operations (I-6): run / stop / pause-resume — operator+ (grant-aware).
		mux.HandleFunc("POST /api/installations/{id}/chains/{cid}/run", requireInstRole(mgr, deps.Store, auth.RoleOperator, handleChainRun(deps.Store, deps.Clients)))
		mux.HandleFunc("POST /api/installations/{id}/chains/{cid}/stop", requireInstRole(mgr, deps.Store, auth.RoleOperator, handleChainStop(deps.Store, deps.Clients)))
		mux.HandleFunc("POST /api/installations/{id}/chains/{cid}/live", requireInstRole(mgr, deps.Store, auth.RoleOperator, handleChainLive(deps.Store, deps.Clients)))

		// Authoring (I-7): create / update / delete chains — admin (grant-aware).
		mux.HandleFunc("POST /api/installations/{id}/chains", requireInstRole(mgr, deps.Store, auth.RoleAdmin, handleChainCreate(deps.Store, deps.Clients)))
		mux.HandleFunc("PUT /api/installations/{id}/chains/{cid}", requireInstRole(mgr, deps.Store, auth.RoleAdmin, handleChainUpdate(deps.Store, deps.Clients)))
		mux.HandleFunc("DELETE /api/installations/{id}/chains/{cid}", requireInstRole(mgr, deps.Store, auth.RoleAdmin, handleChainDelete(deps.Store, deps.Clients)))

		// User management (I-11) — admin. Registry CRUD (above) stays global-admin.
		mux.HandleFunc("GET /api/users", requireRole(mgr, auth.RoleAdmin, handleUsersList(deps.Store)))
		mux.HandleFunc("POST /api/users", requireRole(mgr, auth.RoleAdmin, handleUserCreate(deps.Store)))
		mux.HandleFunc("PATCH /api/users/{uid}", requireRole(mgr, auth.RoleAdmin, handleUserUpdate(deps.Store)))
		mux.HandleFunc("POST /api/users/{uid}/logout", requireRole(mgr, auth.RoleAdmin, handleUserLogout(deps.Store)))

		// Per-installation grants (I-11b) — admin.
		mux.HandleFunc("GET /api/users/{uid}/grants", requireRole(mgr, auth.RoleAdmin, handleUserGrants(deps.Store)))
		mux.HandleFunc("PUT /api/users/{uid}/grants/{instId}", requireRole(mgr, auth.RoleAdmin, handleSetGrant(deps.Store)))
		mux.HandleFunc("DELETE /api/users/{uid}/grants/{instId}", requireRole(mgr, auth.RoleAdmin, handleDeleteGrant(deps.Store)))

		// Saved searches (per user) — viewer+.
		mux.HandleFunc("GET /api/saved-searches", requireRole(mgr, auth.RoleViewer, handleSavedSearchesList(deps.Store)))
		mux.HandleFunc("POST /api/saved-searches", requireRole(mgr, auth.RoleViewer, handleSavedSearchCreate(deps.Store)))
		mux.HandleFunc("DELETE /api/saved-searches/{sid}", requireRole(mgr, auth.RoleViewer, handleSavedSearchDelete(deps.Store)))

		// Cross-installation search (executions / logs) — viewer+.
		mux.HandleFunc("GET /api/search/executions", requireRole(mgr, auth.RoleViewer, handleSearchExecutions(deps.Store, deps.Clients)))
		mux.HandleFunc("GET /api/search/logs", requireRole(mgr, auth.RoleViewer, handleSearchLogs(deps.Store, deps.Clients)))

		// Alerting (I-14): the failure feed is viewer+; channel management is admin.
		mux.HandleFunc("GET /api/alerts", requireRole(mgr, auth.RoleViewer, handleAlertsList(deps.Store)))
		mux.HandleFunc("GET /api/alert-channels", requireRole(mgr, auth.RoleAdmin, handleAlertChannelsList(deps.Store)))
		mux.HandleFunc("POST /api/alert-channels", requireRole(mgr, auth.RoleAdmin, handleAlertChannelCreate(deps.Store)))
		mux.HandleFunc("PATCH /api/alert-channels/{cid}", requireRole(mgr, auth.RoleAdmin, handleAlertChannelUpdate(deps.Store)))
		mux.HandleFunc("DELETE /api/alert-channels/{cid}", requireRole(mgr, auth.RoleAdmin, handleAlertChannelDelete(deps.Store)))
		mux.HandleFunc("POST /api/alert-channels/{cid}/test", requireRole(mgr, auth.RoleAdmin, handleAlertChannelTest(deps.Store)))
	} else {
		// No control DB: report 503 across the API. "GET /api/" is safe beside
		// "GET /" (same method, more specific path); non-GET routes are enumerated.
		unavailable := func(w http.ResponseWriter, r *http.Request) {
			writeErr(w, http.StatusServiceUnavailable, "control database not configured")
		}
		mux.HandleFunc("GET /api/", unavailable)
		for _, p := range []string{
			"POST /api/auth/setup", "POST /api/auth/login", "POST /api/auth/logout",
			"POST /api/installations", "PATCH /api/installations/{id}",
			"DELETE /api/installations/{id}", "POST /api/installations/{id}/test",
			"POST /api/installations/{id}/cron/validate",
			"POST /api/installations/{id}/ai/explain-run",
			"POST /api/installations/{id}/chains/{cid}/run",
			"POST /api/installations/{id}/chains/{cid}/stop",
			"POST /api/installations/{id}/chains/{cid}/live",
			"POST /api/installations/{id}/chains",
			"PUT /api/installations/{id}/chains/{cid}",
			"DELETE /api/installations/{id}/chains/{cid}",
			"POST /api/users", "PATCH /api/users/{uid}", "POST /api/users/{uid}/logout",
			"PUT /api/users/{uid}/grants/{instId}", "DELETE /api/users/{uid}/grants/{instId}",
			"POST /api/alert-channels", "PATCH /api/alert-channels/{cid}",
			"DELETE /api/alert-channels/{cid}", "POST /api/alert-channels/{cid}/test",
			"POST /api/saved-searches", "DELETE /api/saved-searches/{sid}",
		} {
			mux.HandleFunc(p, unavailable)
		}
	}

	// SPA: serve embedded assets + index.html fallback (FRONTEND_DIST in dev).
	mux.Handle("GET /", web.Handler(cfg.FrontendDist))

	return withCommon(mux, cfg.CookieSecure)
}

// withCommon sets baseline security headers. HSTS is emitted only when secure
// cookies are enabled (i.e. the deployment is behind TLS).
func withCommon(next http.Handler, hsts bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if hsts {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}
