# pg_timetable Studio — Build Plan

Phased roadmap. Each milestone is independently shippable and demoable. Roles in parentheses indicate the minimum role that benefits. See **CONCEPT.md** for architecture and **gui_spec.md** for screen detail. The increment-level **engineering** plan that executes these phases — with current status and the next-up checklist — lives in **DEVELOPMENT.md**.

Legend: 🟢 user-visible value · 🔧 infra/enabling · ✅ acceptance criteria.

---

## Decisions locked (2026-06-22)

- **License:** PostgreSQL License (pure open source).
- **Target version:** pg_timetable **v6.x** (6.3.0+); schema is introspected on connect (no v5/v4 in v1).
- **Build order:** a **vertical slice first**, then widen — see below.

## First vertical slice (cuts across M0–M2)

The smallest end-to-end path that proves the architecture and demos well:

1. **Dev harness** — `docker-compose` with PostgreSQL + the official `cybertecpostgresql/pg_timetable` worker + a seed of sample chains. Doubles as the demo stack.
2. **Foundation** — `cmd/server` → `bin/pgtt_gui`: env config, `/health`, idempotent `timetable_gui` bootstrap, AES-GCM DSN crypto.
3. **Register + connect** an installation (DSN encrypted), test connection (schema + version + chain count).
4. **Read path** — list chains and render one chain as the `G1` pipeline (read-only).
5. **Frontend shell** — React/Vite, installation switcher, the shared pipeline component.

**Definition of done:** `docker compose up` → log in → register the seeded installation → see its chains → open one and view its pipeline.

---

## M0 — Skeleton & bootstrap 🔧

Stand up the shell, end to end, with nothing real yet.

- Repo layout per CONCEPT §10; `go.mod` (Go 1.25, `pgx/v5`, `x/crypto`, `robfig/cron/v3`); `compile.sh`, `reset.sh`, `Makefile`.
- `cmd/server/main.go`: env config (`envOr`), structured logging, graceful shutdown, `/health`.
- `control.Bootstrap`: idempotent `timetable_gui` DDL against `PGTT_GUI_CONTROL_DSN`.
- `crypto.AESGCM` encrypt/decrypt; key from `PGTT_GUI_SECRET`.
- Frontend shell: Vite + React + TS, app layout (sidebar + topbar), TanStack Query, i18n scaffold, design tokens; **embedded via `go:embed`** with `FRONTEND_DIST` dev override.
- `Dockerfile` (multi-stage) + `docker-compose.dev.yml` (a Postgres for the control DB).

✅ `docker compose up` serves the UI; `/health` green; `timetable_gui` schema created idempotently; `make check` (gofmt/vet/tsc) passes.

---

## M1 — Installations & connectivity 🟢 (Admin)

Register and reach real pg_timetable databases.

- `control.registry`: CRUD for `installation` (DSN encrypted on save).
- `db.pool`: lazy per-installation `pgxpool` cache + health checks; schema-qualified everywhere.
- `POST /installations/{inst}/test`: connect, confirm the `timetable` schema exists, read pg_timetable version + PostgreSQL version, count chains.
- Worker REST probe (`/liveness`, `/readiness`) when `worker_api_url` set.
- UI: Installations list (health badges), add/edit form (host/port/db/user/pw, schema_name, client_name, worker URL, color/tags, prod flag), "Test connection".
- First-run admin setup flow (create first Admin user).

✅ Register a real installation, test succeeds, version + chain count shown; bad credentials surface a clear error; DSN stored encrypted (verify ciphertext in DB).

---

## M2 — Read-only observability 🟢 (Viewer)

The "see everything" release — safe, no mutations.

- `timetable.chains/tasks/params/runs/logs/live` read queries (paginated, filtered, schema-qualified).
- **Dashboard** (per-installation + all-installations roll-up): chain counts (live/paused/on-demand), next runs, recent failures, workers online.
- **Chains list** (AG-Grid): name, schedule (decoded), live/paused, last run + status, client_name, next run.
- **Chain detail**: header (all chain fields) + **pipeline visualization** (ordered task cards, transaction boundary, error policy, `on_error` branch) + params.
- **Runs view**: `execution_log` grid with filters (chain/client/status/time) + run detail drawer (full `output`).
- **Logs view**: `timetable.log` with level/client/text/time filters.
- **Live view**: `active_session` + `active_chain`, auto-refresh.

✅ A Viewer can browse all chains, read any run's output, see live workers — across multiple installations via the switcher — with zero write capability.

---

## M3 — Operations 🟢 (Operator)

Act on chains without editing them.

- Run now → `notify_chain_start` (or worker `/startchain` when configured).
- Stop → `notify_chain_stop` (or `/stopchain`).
- Pause/Resume → `resume_job`/`pause_job` (`live` toggle).
- Every action: role check, prod-tag confirm step, `gui_audit` row, optimistic UI + toast.

✅ Operator runs a chain and sees it appear in Live + a new `execution_log` row; pauses a chain and sees `live=false`; all actions appear in GUI audit; Viewer cannot perform any of these.

---

## M4 — Authoring 🟢 (Admin)

Create and edit chains, tasks, parameters, schedules — no `psql`.

- **Quick job** wizard → `add_job` (single-task chain).
- **Full chain editor**: all `chain` fields incl. `on_error`, `max_instances`, `timeout`, `exclusive_execution`, `self_destruct`, `client_name`.
- **Task editor**: add (`add_task`)/reorder (`move_task_up/down`)/edit/delete (`delete_task`); fields `kind`, `command`, `run_as`, `database_connection`, `ignore_error`, `autonomous`, `timeout`; disable-step via detach (`chain_id=NULL`).
- **Param editor**: schema-aware forms for all 10 BUILTINs; array editors for SQL/PROGRAM; raw-JSON fallback with validation.
- **Cron builder**: field builder + raw input + "explain" + next-5-runs preview; validate via `::timetable.cron`.
- **SQL/PROGRAM editor**: CodeMirror 6.
- Clone chain; unsaved-changes guard; diff-before-save.

✅ Build a multi-step chain from scratch in the UI (incl. a SendMail BUILTIN with the form), schedule it, save, and watch the worker run it on schedule; edits are audited and reflected in the DB.

---

## M5 — Search & audit 🟢 (Viewer)

Make history findable.

- Unified search across `execution_log`, `log`, `gui_audit` (source toggle).
- Filters: time range, installation, chain/client, status/level, text.
- `pg_trgm` detection + optional Admin "optimize" (helper index); ILIKE fallback.
- Saved searches (personal/shared); CSV export; table-size + retention panel.
- Cross-installation search (fan-out, capped + clearly labeled).

✅ Find every failed run mentioning a string in `output` within a date range, across installations; save the search; export to CSV.

---

## M6 — Visualization deep 🟢

Turn data into pictures.

- **Run timeline (Gantt)** over `execution_log` (ECharts custom series); color by `returncode`; running/crashed states.
- **Schedule week-heatmap** + overlap/storm detection.
- **Status calendar/heatmap** (success/fail per chain per day).
- **System map**: workers ↔ chains ↔ external DBs (`database_connection`) as an ECharts graph/Sankey.

✅ The Gantt shows last 24h of executions with correct durations/colors; the system map correctly links workers, chains, and any external `database_connection`s.

---

## M7 — Import / export & bulk 🟢 (Admin)

Interop with pg_timetable's own formats.

- Export chain → **YAML** (pg_timetable's job YAML format) and JSON.
- Import YAML/JSON → preview + diff → apply.
- Clone across installations (e.g. promote staging → prod) with a diff view.
- Bulk pause/resume/run/delete with confirmation.

✅ Export a chain, import it into another installation, and confirm an identical chain is created; promote a staging chain to prod via diff.

---

## M8 — Auth hardening & RBAC depth 🔧🟢

- Full session lifecycle (TTL, logout-all, rotation); brute-force throttling; secure-cookie/HSTS toggles.
- Per-installation grants (Viewer/Operator/Admin per installation).
- User management UI; password reset; first-run hardening.
- **OIDC `Provider`** (optional, env-gated) implementing the same interface — SSO drop-in.
- GUI audit completeness review (before/after `detail`).

✅ A user can be Operator on staging and Viewer on prod; OIDC login works against a test IdP without changing handler code.

---

## M9 — Polish, docs, release 🟢

- i18n EN/DE complete; theming (incl. dark); accessibility pass (WCAG AA: contrast, keyboard, focus, targets).
- Empty/error/loading states everywhere; correlation-ID surfacing in error toasts.
- User & admin docs; least-privilege role SQL snippet; compatibility matrix (pg_timetable v5/v6).
- One-command demo `docker-compose` with worker + seeded chains.
- CI: build, test, lint, multi-arch Docker image, signed release binaries (Linux/macOS/Windows).

✅ Fresh `docker compose up` yields a populated, themed, localized demo; release artifacts published; docs cover install + least-privilege setup.

---

## Optional later module — Worker orchestration (out of v1 scope)

Spawn/stop/scale `cybertecpostgresql/pg_timetable` worker containers, stream their logs, and surface OS/process status — a clearly-bounded add-on that does **not** block the schedule-management product. Requires Docker/k8s access and its own security review.

---

## Suggested sequencing

`M0 → M1 → M2` delivers a genuinely useful **read-only multi-installation monitor** fast. `M3` then `M4` add operate-then-author. `M5/M6` deepen search and visuals. `M7/M8/M9` round out interop, security, and release. Ship after each milestone.

---

## Stretch backlog

Beyond M0–M9, a curated set of pg_timetable-specific visualizations, wizards, and ops features lives in **ideas_spec.md** — live run playback, the "why didn't it run?" doctor, schedule load forecast, migration from pgAgent/cron/pg_cron, config drift across installations, chain version history, and more.
