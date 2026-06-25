# pg_timetable Studio — Development Plan

How we actually build it. This is the **engineering execution** plan; `build_plan.md` is the **product-phase** roadmap (M0–M9) and this maps onto it. Living document — update the status column as increments land.

---

## Current status

**I-0 · Foundation — done & verified.**

- `backend/` Go 1.26 module; `cmd/server` → `bin/pgtt_gui`: env config, `/health`, graceful shutdown.
- `internal/crypto` AES-256-GCM DSN encryption (tested); `internal/config` env loader; `internal/api` router + `writeJSON` + nosniff middleware (tested).
- `sql/` idempotent `timetable_gui` DDL (installation, app_user, session, gui_audit, saved_search, setting, installation_grant).
- `docker-compose.dev.yml` harness (Postgres + pg_timetable worker + seeded chains); `Makefile`, `.env.example`.
- Gate green: `gofmt` · `go vet` · `go build` · `go test ./...`. Binary serves `/health`.

**I-1 · Control layer — done & verified.**

- `internal/db` control `pgxpool` (+ ping); `internal/control` `Store` over `timetable_gui`: idempotent `Bootstrap` (embedded DDL, simple-protocol, one transaction), installation registry (AES-256-GCM DSN encrypt/decrypt), users (bcrypt, case-insensitive email), audit (jsonb + inet). `main.go` connects + bootstraps + reports user count.
- DDL relocated to `backend/internal/control/sql/` so it embeds inside the module; harness host port moved to **5499** (a local Postgres owns 5432).
- Verified: 4 integration tests green against the harness; binary boots and creates all 7 control tables.

**I-2 · Auth & sessions — done & verified.**

- `internal/auth`: `Provider` interface + local `Manager` (bcrypt login, server-side sessions in `timetable_gui.session`, HttpOnly+SameSite cookie, TTL), role ranking + `requireRole`, first-run `Setup`. `control` gained session CRUD. API: `POST /api/auth/{setup,login,logout}`, `GET /api/me`, an admin-gated demo route; wired through `NewRouter` (nil-manager → 503).
- First-run admin: seeded from `PGTT_GUI_ADMIN_*`, or created via `POST /api/auth/setup`.
- Verified: unit (RBAC matrix, middleware, 503 path) + integration (setup/login/resolve/logout, session expiry); full curl flow against the binary (login → cookie → `/me` → admin ping → logout → 401).

**I-3 · Installations API + connect/test — done & verified.**

- `internal/timetable`: `Clients` (lazy per-installation `pgxpool` cache, evict/close), `Introspect` (Postgres version, schema presence, chain/task/worker counts, migration-id proxy; schema name quoted via `pgx.Identifier`), `ProbeWorker` (`/liveness`+`/readiness`). `control` gained installation update/delete. API: list (viewer+), create/update/delete (admin), `POST /{id}/test` (viewer+), all audited; wired via a `Deps` struct.
- Fixed a `ServeMux` ambiguity (`/api/` subtree vs `GET /`); added `make itest` (runs integration with `-p 1`).
- Verified: unit (worker probe) + integration (introspect present/absent, pool cache+evict) + a full live e2e against a **real pg_timetable worker** (3 seeded chains): login → create → test (`schema_present`, `chains=3`, pg 17.10) → patch → delete; RBAC 401 on unauthenticated write; 3 rows in `gui_audit`.

**I-4 · Read path — done & verified.**

- `internal/timetable`: `ListChains`/`ChainByID` (the `G1` payload — tasks by `task_order` + parameters), `ListRuns` (`execution_log`, filtered + time-bounded), `ListLogs`, `LiveState` (`active_session`+`active_chain`), `cron.go` (`ValidateCron` via the target's own `::timetable.cron`; `NextRuns` for cron / `@every` / `@after` / `@reboot` / on-demand), and analytics (`GetOverview`, `ExecutionsSeries`, `TasksByKind`, `TopFailingChains`). Every identifier schema-qualified via `pgx.Identifier`.
- API (viewer+): overview, chains list/detail, next-runs, runs, logs, live, `analytics/{executions,tasks,top-failing}`, `cron/validate`.
- Verified: cron unit tests + read-path integration against the seeded harness + full HTTP e2e against live data — overview (3 live chains, 44 runs), demo-etl pipeline (BUILTIN→SQL→BUILTIN with params + on_error), `@every` next-runs, runs, live sessions, tasks-by-kind (SQL 3 / BUILTIN 2), cron validate (valid + invalid), 401 without auth.

**I-5 · Frontend shell + Pipeline — done & verified. The vertical slice is closed.**

- `frontend/`: Vite + React 18 + TypeScript (strict) + TanStack Query. Typed `api.ts`/`types.ts`, i18n (EN/DE), app shell (sidebar + installation switcher + login), Dashboard (KPIs + executions + tasks-by-kind + top-failing), Chains list, **Chain detail with the shared `Pipeline` (G1) component**, Runs, Live, Installations admin.
- Embedded via `go:embed` (`internal/web`): `web.Handler` serves hashed assets + SPA fallback; `FRONTEND_DIST` serves from disk in dev (Vite proxy to the API).
- **Scope note:** AG-Grid and ECharts were deferred to a later polish pass — v1 uses the bespoke SVG `Pipeline` + hand-rolled SVG charts + HTML tables. Components are structured so the libraries can be dropped in without API changes.
- Verified: `tsc --noEmit` clean · 5 Vitest tests (pipeline transform) · `vite build` + `go build` (embed) green · serve checks (assets 200, SPA fallback 200, API 401) · **live browser walkthrough**: login → dashboard (3 live chains, 126 runs/24h, SQL 3 / BUILTIN 2) → chains → `demo-etl` pipeline (BUILTIN→SQL→BUILTIN, params, no-rollback / ignore_error badges, `on_error` branch, estimated next-runs).

**I-6 · Operations — done & verified.**

- `internal/timetable/ops.go`: `RunChain` (`notify_chain_start`), `StopChain` (`notify_chain_stop`), `SetChainLive` (pause/resume), plus `OnlineWorkers`/`ChainClientName` for worker resolution. API (operator+): `POST /chains/{cid}/{run,stop,live}`, audited (`chain.run`/`stop`/`pause`/`resume`); the run worker is resolved request → chain `client_name` → first online (409 if none — the orphan-chain guard).
- Frontend: Run / Stop / Pause-Resume controls on Chain detail + Chains rows (operator+), prod-tag confirmations, optimistic refresh; a "running now" indicator on the pipeline + header (polls `active_chain`).
- Verified: ops integration (pause/resume round-trip, run, unknown-chain) + API e2e (pause→`live:false`, resume, run→`worker001`, all audited) + a live browser walkthrough (Pause flips live→paused→Resume in the UI). Full step-by-step run-playback animation deferred to polish.

**I-7 · Authoring — done & verified.**

- `internal/timetable/authoring.go`: `CreateChain` / `UpdateChain` (full-replace in one transaction) / `DeleteChain` (tasks + params cascade). Writes use the **simple query protocol** so text coerces into the `timetable.cron` domain, `command_kind` enum, and `jsonb` without OID registration. API (admin): `POST /chains`, `PUT /chains/{cid}`, `DELETE /chains/{cid}`, audited.
- Frontend `ChainBuilder` (create + edit): chain-settings form (schedule presets + "Check schedule" via the cron-validate endpoint), task editor (kind-aware — SQL/PROGRAM textarea, BUILTIN dropdown of the 10, a per-task JSON parameter, reorder / remove, `run_as` / `autonomous` / `ignore_error` / `timeout`), **draft (`live=false`) by default**. "New chain" on Chains; Edit / Delete on Chain detail (admin).
- Verified: create→read→update→delete integration test + API e2e through the running server + a full browser walkthrough (build a chain in the form → Create → land on its rendered pipeline → Delete → gone from the list).
- Deferred to polish: edit-on-canvas drag/insert (I-7b), full per-BUILTIN parameter forms, multi-parameter rows.

**I-8 · Search & audit — done & verified.**

- Backend: executions text search (ILIKE on command/output, added to `RunFilter`), worker-log search (existing `ListLogs`), and `control.SearchAudit` over `timetable_gui.gui_audit` (installation-scoped, time-bounded, ILIKE on action/summary/user). API: `GET /installations/{id}/audit` (viewer+); `/runs` and `/logs` gained a `q` param.
- Frontend: unified **Search** view — source toggle (Executions / Worker logs / GUI audit), source-aware filters (text, range, status/level), adaptive result tables, **CSV export**; added to the sidebar (EN/DE).
- Verified: integration tests (audit search incl. installation-scope + text-exclude; runs text filter) + a browser walkthrough searching live executions and the GUI audit trail (`chain.run`/`pause`/`resume` + `installation.create`).
- Deferred to polish: saved searches (`saved_search` table already exists), `pg_trgm` "optimize" index, cross-installation fan-out.

**I-9 · Deep visualization — the run doctor shipped.**

- The "why didn't it run?" doctor: `timetable.Diagnose` walks the worker's eligibility chain (live · matching worker online · concurrency vs `max_instances` · blocked by an exclusive chain · last-run outcome) → structured checks + verdict + `ok`. API `GET /chains/{cid}/doctor` (viewer+); frontend `Doctor` panel behind a Diagnose button on Chain detail.
- Verified: integration test (healthy + paused) + a live browser walkthrough — diagnosed an **orphan chain** routed to an offline worker: red verdict "No matching worker is online", with the failing check pinpointed.
- Deferred to polish backlog: run timeline (Gantt), status calendar / schedule heatmaps, system map — chart-plumbing; the doctor was the highest-value, most pg_timetable-specific piece of I-9.

**I-12 · Packaging — production Docker image + CI shipped (closes "full dockerfile support" from the brief).**

- Multi-stage `Dockerfile`: node → Vite build, golang → static `CGO_ENABLED=0` binary with the UI embedded (`go:embed`), final `gcr.io/distroless/static:nonroot`; version stamped via `-ldflags`. `.dockerignore` keeps the context lean.
- `docker-compose.yml`: one-command full demo (Postgres + pg_timetable worker + seeded chains + Studio); `make up` / `make down` / `make docker-build`.
- CI (`.github/workflows/ci.yml`): backend (gofmt/vet/unit + integration against a Postgres service), frontend (tsc/vitest/build), and a docker-build job.
- Verified: image builds (**13 MB**) and runs — connects to the control DB, serves `/health`, the embedded UI (`#root` + hashed assets 200), and the API (`/me` → 401).
- Build note: built with the legacy builder (`DOCKER_BUILDKIT=0`) here because BuildKit had wedged on this shared host; the Dockerfile is standard and builds under BuildKit on a healthy daemon. Deferred: multi-arch (`buildx`), signed release binaries, a11y pass, full i18n.

**I-10 · Export / import / clone — done & verified (portable JSON).**

- `timetable.ExportChain` renders a chain as a portable `ChainSpec`; API `GET /chains/{cid}/export` (viewer+). Import = the existing `POST /chains`; clone = export → rename → create (client-side, any target installation).
- Frontend: Export (download JSON) + Clone (copy as draft) on Chain detail; an Import panel on Chains (paste JSON → create as draft).
- Verified: export round-trip integration test + live API export + clone (`demo-etl-clone`) + a browser import (`imported-chain` created from pasted JSON).
- Deferred: pg_timetable-native YAML mapping — the current format is Studio's portable JSON (the same shape `CreateChain` consumes), which round-trips and powers clone across installations.

**I-11 · Auth hardening + user management — done & verified.**

- User management (admin): list / create / set-role / enable-disable / force sign-out — all audited. API `GET|POST /api/users`, `PATCH /api/users/{uid}`, `POST /api/users/{uid}/logout`.
- Session hardening: in-memory login throttle (5 failures per email/min → HTTP 429); disabling a user revokes their sessions and blocks login; `Strict-Transport-Security` emitted when `AUTH_COOKIE_SECURE` is on.
- Frontend: a Users view (admin nav) — role dropdown, enable/disable, sign-out, add-user form, with self-row protection (you can't lock yourself out).
- Verified: throttle unit test + user-management integration test (gofmt/vet/build green); live API (create 201, role/disable 200, throttle 401×5→429, disabled-login 401, HSTS present-with-TLS / absent-without); browser (Users list + disable→enable mutation loop + self-protection).
- **Per-installation grants (I-11b):** `requireInstRole` authorizes installation-scoped routes by the caller's *effective* role = max(global role, grant) — grants elevate, are scoped per installation, and are bounded to the granted level. API `GET /api/users/{uid}/grants`, `PUT|DELETE .../grants/{instId}`; the installations list returns each `effective_role`; a per-user Access panel in the Users view manages them.
- Verified (grants): grant round-trip + role-max unit tests; live authz as a global viewer with an operator grant on inst1 — run 200 on inst1 / 403 on inst2 / 403 create-chain (elevation bounded); browser (Access panel sets `local-harness: operator`).
- Deferred (Phase 2): **OIDC** provider — the `auth.Provider` seam is ready; needs an IdP to verify.

**Saved searches (Search polish):** per-user named filter presets on the `saved_search` table that already existed in `04_misc.sql` (reused its `query` jsonb column rather than duplicating). `GET|POST /api/saved-searches`, `DELETE /api/saved-searches/{sid}`, ownership-scoped. Search view gets a "Save search" button + a "Saved:" chip bar (click to load, × to delete). Verified: round-trip + ownership-isolation test; live API (create 201 / delete 204); browser (chip applied `status=failed` → results filtered to none).

**Theme toggle + dark-mode QA (UX polish):** the dark palette was OS-only; refactored `index.css` so the dark vars apply via both `prefers-color-scheme` *and* an explicit `:root[data-theme="dark"]`. Added a topbar Auto/Light/Dark toggle (`lib/theme.ts`, persisted to localStorage, applied in `main.tsx` before first paint to avoid flash). Verified in-browser: Dashboard (charts/donut/KPIs), Schedule timeline (SVG), and the Pipeline (kind-colored nodes) all render cleanly in dark — every view themes off CSS vars, so the palette flips uniformly.

**SQL export (native interop):** pg_timetable keeps chains as table rows (no canonical chain-YAML), so the genuinely native export is a runnable SQL script. `ExportChainSQL` emits a `DO` block of INSERTs into `chain`/`task`/`parameter` mirroring exactly the columns `CreateChain` writes (escaping via doubled quotes, jsonb casts, schema-qualified idents). `GET /chains/{cid}/export?format=sql` returns it as a `.sql` download; Chain detail gets "Export JSON" + "Export SQL". Verified by **executing** the generated SQL against the harness — it recreates the chain (3 tasks + params) — plus a live curl of the endpoint.

**Cross-installation search (multi-install + audit, from the brief):** `GET /api/search/executions` and `/search/logs` fan a filter across every enabled installation, tag each row with its origin, merge + time-sort, cap, and **report skipped installations** (unreachable ones are never silently dropped). Search view gets an "All installations" toggle that adds an Installation column + a skipped banner. Verified: a 2nd installation on the same DB returned 250+250 tagged/merged rows while a deliberately broken one landed in `skipped:['broken']`; browser shows interleaved `local-harness`/`local-harness-2` rows.

**i18n — four languages (English, Spanish, German, Hindi).** `i18n.tsx` extended from EN/DE binary to a 4-language dictionary (~74 keys, every key in all four langs), English fallback, `localStorage` persistence, and a 4-way `<select>` in the topbar (replacing the EN/DE toggle). Wired the dictionary through the main views — nav, Login, Dashboard (KPIs + chart headers + chart empty-states), Chains, ChainDetail (all action buttons), Search (sources/filters/table headers/empty), Schedule, Users, Installations. Verified in-browser: switching shows fully translated nav + Dashboard in ES/DE/HI (Devanagari renders), persists across reload, no English leaks on the landing page. Remaining English (honest gap): deep/low-traffic strings — Runs, Live, Doctor, ChainBuilder, UserGrants, the Installations form, Pipeline internals, and number-heavy stat sentences; plus the a11y pass.

**Scalability — thousands of chains, hundreds of thousands of executions (load-tested).** Seeded 2,000 chains + 300k execution_log rows and measured with `EXPLAIN ANALYZE` + live API timing.
- **The killer:** `ListChains` ran two correlated subqueries against `execution_log` *per chain* (≈600M row reads) → **~20,000 ms**. Rewrote it to LATERAL lookups over only the current page's chains + pagination (limit/offset) + name search + total count → **414 ms** unindexed, **3 ms** indexed; live endpoint **18 ms**.
- **Indexes pg_timetable omits:** `execution_log` ships with no indexes, so every read is a seq scan. Added an opt-in admin action — `POST /installations/{id}/optimize` → `EnsureReadIndexes` creates `CREATE INDEX CONCURRENTLY IF NOT EXISTS` on `execution_log (chain_id, last_run DESC)` and `(last_run DESC)`. Overview 18→5 ms, runs 8→4 ms with them.
- **Schedule** decoupled from `execution_log`/`task` (chain-table-only query) → 141 ms for 2,000 chains.
- **Frontend:** Chains gets server-side pagination (50/page, keepPreviousData), a search box, and an "Optimize" button; runs/analytics were already bounded (interval + `LIMIT`/cap).
- Verified live at 2,003 chains / 303k execs: chains page 18 ms, search 7 ms, overview 16 ms, runs 4 ms; browser pagination + search + optimize all working. Noted follow-up: cap/virtualize the Schedule SVG beyond ~1k rows; index `gui_audit(ts)` if GUI-audit volume grows.

**Dashboard overhaul.** The old executions "chart" was monochrome stretched bars (`preserveAspectRatio=none`) with no axes/legend/labels and only the buckets that had data — uninformative.
- `ExecutionsSeries` now `generate_series`-zero-fills every bucket → a continuous, truthful timeline.
- `ExecutionsChart` rewritten: real y-axis (nice-ceil ticks + gridlines), x-axis time labels, **stacked OK / Failed / Running** segments (green/red/amber), a legend, a total, and per-bar hover tooltips (`time · n · k ok · k failed`).
- New **Success rate (24h)** KPI; donut gets a center total + per-kind percentages; Top-failing gets a positive **"✓ All chains healthy"** empty state.
- Verified in-browser with injected failures/running (stacked red/amber, 98%, populated top-failing) and in the healthy state (100%, all-healthy).

**Chain builder — runtime validation.** The builder previously only checked on submit (and the schedule via a manual button), so garbage like `@every fsafsadadasdas` was only caught on save. Now: the schedule is validated live (debounced) against the target's own `timetable.cron` domain → inline ✗ reason or ✓ kind + next-run preview; name (required), max-instances (positive integer), timeout (≥ 0), per-task command (required / BUILTIN chosen), and per-task parameter (valid JSON) all validate live with red borders + messages; the **Save button is disabled** until the whole form is valid. Verified in-browser: invalid cron → ✗ + Save off; valid cron + name + command → ✓ + Save on.

**Runs view — filter / limit / chain association.** Was a flat unfiltered 100-row list of anonymous executions (kind + command, no idea which chain). Now `ListRuns` LEFT JOINs chain + task so each row carries its `chain_name` + step (`task_name`), and `RunFilter` gains a chain-name ILIKE filter. The Runs view gets a filter bar (chain, command/output text, status, range, **limit** 50/100/200), **Chain** + **Step** columns (so you see exactly which chain/step each execution belongs to — e.g. demo-etl → announce / aggregate / cooldown), and offset Prev/Next paging (`keepPreviousData`). Verified live: chain filter `demo-etl` → 48 rows all demo-etl; `status=failed`, command-text, and offset paging all work; joins stay cheap (PK lookups on the ≤limit page, over the `last_run`-indexed window).

**Decisions locked:** PostgreSQL License · target pg_timetable v6.x (introspect on connect) · vertical-slice-first.
**Open:** Go module path is a placeholder pending the repo-home decision.

---

## How we work

**Backend** — Go 1.26, stdlib `net/http` (Go 1.22+ routing), `pgx/v5`, inline parameterized SQL (no ORM). `snake_case.go` files, `handleXxx` handlers, `writeJSON`/`httpError` with correlation IDs, a `doc.go` per package. Schema-qualified SQL always (never hardcode `timetable`). Mutations set `application_name='pgtt_gui:<email>'` and write a `gui_audit` row.

**Frontend** — React 18 + TypeScript (strict) + Vite + TanStack Query + AG-Grid + ECharts + custom CSS tokens + i18n (EN/DE). Shared `Pipeline` component powers view / edit / playback. Built UI embedded via `go:embed`; `FRONTEND_DIST` overrides for dev.

**SQL** — only `timetable_gui` is ours and is bootstrapped idempotently; we never DDL a target's `timetable` schema. Reads against targets are time-bounded and paginated.

**Testing tiers**
1. **Unit** — Go `testing` (crypto, cron, query builders) and Vitest (transforms, components).
2. **Integration** — against the dev harness; gated by `PGTT_TEST_DSN` so they skip when no DB.
3. **Smoke** — a `cmd/smoke` binary that drives the running server end-to-end (mirrors the reference project's smoke test).
4. **E2E** — Playwright over the embedded UI (later).

**Definition of done (every task):** builds; `gofmt`/`go vet`/`tsc` clean; tests added and green; relevant spec/doc updated; manually checked against the harness; mutations audited.

**Process** — feature branches + PRs; CI gate (below); a pre-commit hook running `gofmt`, `go vet`, `tsc`. Conventional-commit messages.

---

## Increment plan

Each increment is independently shippable. Size is **relative** effort (S/M/L), not calendar time.

| # | Increment | Maps to | Size | Status |
|---|-----------|---------|------|--------|
| I-0 | Foundation + harness | M0 | M | ✅ done |
| I-1 | Control layer & persistence (pgx, bootstrap, registry, users, audit) | M0/M1 | M | ✅ done |
| I-2 | Auth & sessions (local + RBAC) | M1 | M | ✅ done |
| I-3 | Installations API + connect/test (introspection) | M1 | S | ✅ done |
| I-4 | Read path (chains, tasks, params, runs, logs, live, cron) | M2 | L | ✅ done |
| I-5 | Frontend shell + shared Pipeline component + dashboard | M2 | L | ✅ done |
| — | **▲ vertical slice (I-1→I-5) complete** — login → chains → pipeline → live dashboard | | | ✅ |
| I-6 | Operations (run/stop, pause/resume) + live playback | M3 | M | ✅ done |
| I-7 | Authoring v1 — form-based builder, cron builder, validate, test-run, diff | M4 | L | ✅ done |
| I-7b | Edit-on-canvas (drag/insert) layered onto Pipeline | M4 | M | backlog |
| I-8 | Search & audit (execution_log / log / gui_audit, saved searches) | M5 | M | ✅ done |
| I-9 | Visualization deep — run doctor ✅, schedule timeline ✅; system-map deferred | M6 | L | ✅ |
| I-10 | Export / import / clone (portable JSON; YAML deferred) | M7 | M | ✅ done |
| I-11 | Auth hardening + user mgmt + per-installation grants (OIDC deferred) | M8 | M | ✅ auth |
| I-12 | Packaging — Docker image ✅, compose ✅, CI ✅; multi-arch/release deferred | M9 | M | ✅ pkg |

### Near-term detail

**I-1 · Control layer & persistence**
- `internal/db/pool.go` — `pgxpool` factory + health for the control DB.
- `internal/control/bootstrap.go` — `go:embed sql/*.sql`; run files in order, idempotently, on startup.
- `internal/control/registry.go` — installation CRUD; encrypt DSN on write (`crypto`), decrypt on read.
- `internal/control/users.go` — create/list users, bcrypt hashing (`golang.org/x/crypto/bcrypt`).
- `internal/control/audit.go` — `Record(...)` insert helper.
- Wire `main.go`: open control pool + `Bootstrap` when `PGTT_GUI_CONTROL_DSN` set; fail fast on error.
- Deps added: `pgx/v5`, `x/crypto`. Tests: bootstrap-twice idempotency + registry round-trip (integration, `PGTT_TEST_DSN`).
- ✅ Server creates `timetable_gui`, survives restart; an installation round-trips with an encrypted DSN.

**I-2 · Auth & sessions**
- `internal/auth/` — `Provider` interface; `local.go` (bcrypt verify); `session.go` (random token, store SHA-256 in `session`, HttpOnly/Secure cookie, TTL); `rbac.go` (`requireRole` middleware); first-run admin setup.
- API: `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/me`.
- Tests: login/logout, expiry, RBAC matrix.
- ✅ Log in as the seeded admin; protected routes 401 without a session; `/api/me` returns role.

**I-3 · Installations API + connect/test**
- `internal/timetable/client.go` — lazy per-installation `pgxpool` cache; `introspect.go` — schema present? pg_timetable + PostgreSQL version, chain count; `worker_api.go` — optional `/liveness`,`/readiness`.
- API: installations CRUD (admin), `POST /api/installations/{id}/test`.
- ✅ Register the harness installation; "test" returns version + chain count.

**I-4 · Read path**
- `internal/timetable/`: `chains.go`, `tasks.go`, `params.go`, `runs.go` (execution_log), `logs.go`, `live.go` (active_session/active_chain), `cron.go` (validate via `::timetable.cron`; next-run in Go — `robfig/cron` + `@every`/`@after`/`@reboot`).
- API: list chains · chain detail (`G1` payload) · runs · logs · live · overview + the M2 analytics aggregates (`/analytics/*`).
- Tests: query shaping against seeded chains; cron next-run unit tests.
- ✅ API returns the seeded chains, the `demo-etl` pipeline payload, and `heartbeat` run history.

**I-5 · Frontend shell + Pipeline**
- Scaffold `frontend/` (Vite + TS strict, the agreed stack), `api.ts`, `types.ts`, i18n, app layout (sidebar, top bar, **installation switcher**), login view.
- Shared `Pipeline` component (view mode) from the `G1` payload; Chains list (AG-Grid); Chain detail; Runs; Live; Dashboard (ECharts: `C1/C4/C5/C7`).
- `go:embed` the Vite build into the binary; dev `FRONTEND_DIST` + Vite proxy.
- Tests: Vitest for the pipeline transform + a component or two; `tsc --noEmit`.
- ✅ **Vertical slice done:** log in → register the seeded installation → see chains → open `demo-etl` → view its pipeline; dashboard shows heartbeat data.

### Later increments (product detail in build_plan.md / the specs)

I-6 Operations (`builder_spec`/`charts_spec` playback) · I-7 Authoring (`builder_spec`) · I-8 Search (`gui_spec §9`) · I-9 Deep viz incl. the run doctor (`ideas_spec`, `charts_spec`) · I-10 Import/export (`gui_spec §7`) · I-11 Auth hardening + OIDC (`CONCEPT §6`) · I-12 Release.

---

## Critical path & parallelism

```
I-1 ──▶ I-2 ─┐
       I-3 ─┴─▶ I-4 ──▶ I-5  (slice)
```
- **I-1 unblocks everything server-side** — do it first.
- I-2 (auth) and I-3 (installations) can proceed in parallel once I-1 lands.
- I-4 needs a connected installation (I-3); the I-5 shell can be scaffolded against stubbed endpoints in parallel with I-4, then wired to real ones.

---

## CI / CD

- **PR gate (GitHub Actions):** `gofmt -l` (fail on diff) · `go vet` · `go test` · `golangci-lint` · frontend `tsc --noEmit` + `vitest` + `vite build` · `docker build`.
- **Integration job:** spin the dev harness (services container), run integration + smoke tests with `PGTT_TEST_DSN` set.
- **Release workflow:** on tag → build multi-arch static binary (`CGO_ENABLED=0`) with embedded UI → distroless image → publish image + signed binaries (Linux/macOS/Windows).

---

## Risks & watch-list

| Risk | Handling |
|---|---|
| Repo home / module path undecided | Placeholder now; one `go mod edit -module` + sed when settled. |
| pg_timetable version differences | Introspect `information_schema` + version on connect; feature-flag; prefer helper functions. |
| `execution_log` volume | Time-bounded, paginated, bucketed aggregates; optional `pg_trgm` index via explicit admin action. |
| Cron next-run correctness | Validate via `::timetable.cron`; compute preview in Go, label "estimated — worker authoritative". |
| Integration tests need a DB | Gate on `PGTT_TEST_DSN`; harness in CI; unit-testable layers stay pure. |
| Edit-on-canvas complexity | Ship form-based builder (I-7) first; canvas editing (I-7b) is separable. |

---

## Do next (all core increments complete — remaining is polish / Phase 2)

Brief + I-10 (export/import/clone) + I-11 (auth hardening + user management + per-installation grants) are done and verified. What's left is optional:

- [ ] **OIDC** SSO provider (env-gated; the `auth.Provider` seam is ready — needs an IdP to verify)
- [ ] Packaging polish: multi-arch (`buildx`) images + signed release binaries
- [ ] Viz / UX polish: system-map · `pg_trgm` · edit-on-canvas · per-BUILTIN parameter forms · AG-Grid / ECharts · run-playback · i18n deep-view strings + a11y pass (4-language infra + main views done: en/es/de/hi)

**Schedule timeline (I-9 viz):** a `GET /api/installations/{id}/schedule?hours=` endpoint (`NextRunsWithin` projects cron/`@every` fire times within a window, capped at 200/chain) + an SVG **Upcoming runs** view (6h/24h/72h selector, one row per scheduled chain, markers per predicted run, `+more` when capped, non-time-scheduled chains listed separately). Verified: `NextRunsWithin` unit test; browser at 24h and 6h — caught & fixed a nil-slice→`null` JSON bug on the 0-runs-in-window case.
