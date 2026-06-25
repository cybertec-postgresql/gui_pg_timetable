# pg_timetable Studio — Concept & Architecture

Status: **building — foundation** · Target pg_timetable: **v6.x (6.3.0+)**, schema introspected on connect · License: **PostgreSQL License** · Last updated: 2026-06-22

---

## 1. Vision & goals

pg_timetable is a fully **database-driven** scheduler: a worker process connects to PostgreSQL, reads a `timetable` schema, and executes *chains* of *tasks* on a *cron* schedule. Everything — definitions, parameters, run history, live state — lives in ordinary tables. There is no GUI today.

**pg_timetable Studio** is a web application that turns that schema into a friendly, safe, multi-installation control panel.

### Product goals

1. **Multi-installation first.** Register and switch between many pg_timetable databases (prod, staging, per-customer). One UI, many targets.
2. **Make chains visible.** Render each chain as an ordered task pipeline with its schedule, transaction boundary, error handling, and parameters — readable at a glance.
3. **Operate safely.** Run-now, stop, pause/resume, enable/disable — gated by role, always audited.
4. **Author without `psql`.** Create and edit chains, tasks, parameters, and schedules through guided forms, with schema-aware editors for the 10 BUILTIN tasks and a cron builder with next-run preview.
5. **Search the audit.** Full-text-style search across execution history, worker logs, and GUI actions — across time and across installations.
6. **Open & self-hostable.** One static binary, embedded UI, a clean `Dockerfile`, and a one-command demo stack. No proprietary dependencies.

### Non-goals (v1)

- **Not** a replacement for the pg_timetable worker. Studio never executes chains itself; the worker remains the authority.
- **Not** a worker-orchestration platform (no spawning/scaling worker containers). Workers are deployed by the operator. *(Designed as an optional later module — see build_plan.md.)*
- **Not** a general SQL IDE. SQL editing is scoped to task commands.

### Design principles

- **The database is the API.** 95% of features are plain SQL against the target's `timetable` schema. The worker's REST API is an *optional enhancement* for health + faster start/stop.
- **Least privilege & non-destructive.** Studio never runs DDL on a user's `timetable` schema. It needs only DML + `EXECUTE` on pg_timetable's helper functions. It owns and bootstraps exactly one schema: its own `timetable_gui`.
- **Every mutation is attributable.** Each write sets `application_name` on the connection and records a `timetable_gui.gui_audit` row (who, what, which installation, before/after).
- **Match the house style.** Same stack and conventions as `cybertec_finance_planning` (see §10).

---

## 2. pg_timetable model (the domain we wrap)

Three abstraction levels (from pg_timetable's own docs):

| Level | Meaning | Table |
|------|---------|-------|
| **Command** | *What* to do — a `SQL` snippet, an external `PROGRAM`, or a `BUILTIN` | (the `kind` + `command` of a task) |
| **Task** | A *step* in a chain: order, parameters, error handling | `timetable.task` + `timetable.parameter` |
| **Chain** | *If / when / how often* a sequence of tasks runs | `timetable.chain` |

Critical facts that shape the UI:

- **A chain is a *linear, ordered* sequence of tasks — not a DAG.** Tasks run in `task_order`. All tasks of a chain execute **inside one transaction** (so `SQL` steps roll back together); `autonomous`, `PROGRAM`, and `BUILTIN` steps cannot be rolled back. → We visualize chains as a **stepper/pipeline**, drawing the transaction boundary and per-step error policy, *not* as a graph editor.
- **Scheduling** uses an enhanced cron string in `run_at` (a `timetable.cron` domain) at **PostgreSQL server time zone**, plus `@every <interval>`, `@after <interval>`, `@reboot`. `run_at = NULL` ⇒ the chain only runs **on demand** (triggered via `notify_chain_start`).
- **`live`** gates scheduled execution (pause/resume = toggle `live`). **`max_instances`** caps concurrency (NULL = unlimited). **`client_name`** routes a chain to a specific worker (NULL = any). **`exclusive_execution`** pauses all other chains while it runs. **`self_destruct`** deletes the chain after a successful run. **`on_error`** holds SQL to run if a (non-`ignore_error`) task fails.
- A **task with `chain_id = NULL` is disabled** — a clean way to temporarily detach a step.

### Schema reference (read/written by Studio)

```
timetable.chain(chain_id, chain_name UNIQUE, run_at timetable.cron, max_instances int,
                timeout int, live bool, self_destruct bool, exclusive_execution bool,
                client_name text, on_error text)
timetable.task(task_id, chain_id→chain, task_order double, task_name, kind command_kind,
               command text, run_as text, database_connection text, ignore_error bool,
               autonomous bool, timeout int)
timetable.parameter(task_id→task, order_id int, value jsonb, PK(task_id,order_id))
timetable.execution_log(chain_id, task_id, txid, last_run, finished, pid, returncode,
                        ignore_error, kind, command, output, client_name, params)
timetable.log(ts, pid, log_level log_type, client_name, message, message_data jsonb)
timetable.active_session(client_pid, server_pid, client_name, started_at)
timetable.active_chain(chain_id, client_name, started_at)
-- types: command_kind ENUM('SQL','PROGRAM','BUILTIN'); log_type ENUM('DEBUG','NOTICE','INFO','ERROR','PANIC','USER')
```

### Helper functions (Studio's write path)

Rather than hand-rolling INSERTs, Studio prefers pg_timetable's own functions where they exist (forward-compatible, validated):

| Function | Use in Studio |
|---|---|
| `add_job(name, schedule, command, params, kind, client_name, max_instances, live, self_destruct, ignore_errors, exclusive) → chain_id` | "Quick job" wizard (single-task chain) |
| `add_task(kind, command, parent_task_id, order_delta) → task_id` | Add a step relative to an existing one |
| `move_task_up(task_id)` / `move_task_down(task_id)` | Reorder steps in the builder |
| `delete_task(task_id)` / `delete_job(name)` | Remove step / chain |
| `pause_job(name)` / `resume_job(name)` | Toggle `live` |
| `notify_chain_start(chain_id, worker_name)` | **Run now** (works purely via DB NOTIFY) |
| `notify_chain_stop(chain_id, worker_name)` | **Stop** a running chain |

For fields not covered by helpers (e.g. editing `on_error`, `timeout`, `run_as`, params beyond order 1), Studio issues parameterized `UPDATE`/`INSERT` against the tables directly, inside a transaction, with `application_name` set.

### The 10 BUILTIN tasks (schema-aware param forms)

Each gets a dedicated form in the parameter editor instead of raw JSON:

| BUILTIN | Param JSON shape |
|---|---|
| `NoOp` | *(ignored)* |
| `Sleep` | integer (seconds) |
| `Log` | any JSON (string/object) |
| `SendMail` | object: server/port/user/pass, from, to/cc/bcc[], subject, msgbody, contenttype, attachment[]/attachmentdata[] |
| `Download` | object: `workersnum`, `fileurls[]`, `destpath` |
| `CopyFromFile` / `CopyToFile` | object: `sql`, `filename` |
| `CopyFromProgram` / `CopyToProgram` | object: `sql`, `cmd`, `args[]` |
| `Shutdown` | *(ignored)* |

`SQL` params are a JSON **array** (positional bind values); `PROGRAM` params are an **array of strings** (argv). The editor switches mode by `kind`.

### Worker REST API (optional, per installation)

`GET /liveness` · `GET /readiness` · `GET /startchain?id=` · `GET /stopchain?id=`. Used for health badges and as a faster alternative to NOTIFY for start/stop when a worker base URL is configured.

---

## 3. Core abstraction: the **Installation**

The unit Studio manages is an **Installation** = everything needed to reach one pg_timetable deployment:

```
Installation {
  id, name, slug, color/tag           -- display & grouping
  pg_dsn (encrypted at rest)          -- connection to the database
  schema_name      = 'timetable'      -- pg_timetable supports --schema; multiple schemas per DB
  default_client_name                 -- which worker to target for run/stop (NULL = any)
  worker_api_url   (optional)         -- e.g. http://worker001:8008  for /liveness etc.
  enabled
}
```

- Multiple installations may point at the **same database** with **different `schema_name`s** (pg_timetable allows several `timetable`-style schemas per DB via `--schema`).
- The server holds a **lazy `pgxpool` per installation**, opened on first use, health-checked, and recycled. A small pool (e.g. 2–4 conns) is enough — Studio is read-heavy + occasional writes.
- One installation is also (optionally) the **Control DB** — see §4.

---

## 4. Architecture

```
┌──────────────────────────────────────────────────────────────────────┐
│  Browser — React + TypeScript SPA                                      │
│  Dashboard · Installations · Chains · Chain Builder · Runs · Logs ·    │
│  Live · Search/Audit · Settings (Users, Installations)                 │
└───────────────────────────────▲────────────────────────────────────────┘
                                 │  HTTPS · JSON · HttpOnly session cookie
┌────────────────────────────────┴───────────────────────────────────────┐
│  pgtt_gui server (Go · net/http · single static binary, UI embedded)    │
│                                                                          │
│   auth (RBAC, sessions)   registry      timetable-client (per install)  │
│   ─────────────────────   ──────────    ─────────────────────────────   │
│   control pool ───────────▶ timetable_gui.*  (users, installs, audit)   │
│   per-install pools (lazy) ▶ timetable.*      (chains, tasks, logs…)     │
│   worker REST client ──────▶ worker /liveness /startchain …             │
│   cron engine (next-run preview)   ·   DSN crypto (AES-GCM)             │
└─────▲───────────────────────────────▲───────────────────────────▲───────┘
      │ SQL                            │ SQL                        │ HTTP
┌─────┴──────────┐          ┌──────────┴──────────┐       ┌─────────┴────────┐
│  Control DB    │          │  Installation DB(s) │       │  Worker(s)       │
│  timetable_gui │          │  timetable.* (prod, │       │  pg_timetable    │
│  (+timetable?) │          │  staging, customer) │       │  REST endpoints  │
└────────────────┘          └─────────────────────┘       └──────────────────┘
```

### Backend packages (`backend/internal/`)

| Package | Responsibility |
|---|---|
| `api` | `net/http` router, handlers (`*_handlers.go`), `errors.go` (correlation IDs, `httpError`), middleware, embedded-UI serving |
| `auth` | `Provider` interface, `local.go` (bcrypt), `session.go` (server-side sessions), `rbac.go` (role checks), `oidc.go` *(later)* |
| `control` | Bootstrap + access to `timetable_gui`: installation registry, users, GUI audit, saved searches |
| `timetable` | Per-installation client. One file per concern: `chains.go`, `tasks.go`, `params.go`, `runs.go` (execution_log), `logs.go`, `live.go` (sessions/active_chain), `cron.go` (parse/validate/next-run), `builtins.go` (BUILTIN metadata), `ops.go` (notify start/stop, pause/resume), `worker_api.go` (REST) |
| `db` | `pgxpool` factory, per-installation pool cache, DSN builder, health checks |
| `crypto` | AES-GCM encrypt/decrypt of stored DSNs using a key from env |

### Request lifecycle for a target-DB operation

1. Resolve user from session → check role for the route.
2. Resolve installation by `id` (from path) → get/open its pool.
3. Run query/mutation via a `txOn(pool, …)` helper that, for writes, sets `application_name = 'pgtt_gui:<user>'` and wraps in a transaction.
4. On mutation, write a `timetable_gui.gui_audit` row (in the **control** DB).
5. Return JSON via `writeJSON` / `httpError`.

---

## 5. The `timetable_gui` control schema (Studio owns this)

Bootstrapped idempotently at startup in the **Control DB** (chosen via env). This is the *only* schema Studio creates. DDL lives in `sql/`.

```sql
CREATE SCHEMA IF NOT EXISTS timetable_gui;

-- Registered pg_timetable deployments
timetable_gui.installation(
  id bigserial PK, name text UNIQUE, slug text UNIQUE, color text, tags text[],
  dsn_cipher bytea, dsn_nonce bytea,         -- AES-GCM encrypted connection string
  schema_name text DEFAULT 'timetable',
  default_client_name text, worker_api_url text,
  enabled bool DEFAULT true, created_at timestamptz, created_by bigint)

-- GUI users + RBAC
timetable_gui.app_user(
  id bigserial PK, email citext UNIQUE, display_name text,
  role text CHECK (role IN ('viewer','operator','admin')),
  pw_hash text, disabled bool DEFAULT false, created_at timestamptz)

timetable_gui.session(
  token_hash bytea PK, user_id bigint→app_user,
  created_at timestamptz, expires_at timestamptz, ip inet, user_agent text)

-- Optional per-installation role override (Phase 2): user × installation × role
timetable_gui.installation_grant(user_id, installation_id, role, PK(user_id,installation_id))

-- What GUI users did (distinct from pg_timetable's execution_log)
timetable_gui.gui_audit(
  id bigserial PK, ts timestamptz DEFAULT now(), user_id bigint, user_email text,
  installation_id bigint, action text,        -- e.g. 'chain.create','chain.run','task.update'
  target_kind text, target_id text, summary text, detail jsonb, ip inet)

timetable_gui.saved_search(id, user_id, name, scope, query jsonb, shared bool)
timetable_gui.setting(key text PK, value jsonb)   -- retention, feature flags, etc.
```

**Bootstrap:** the Control DB connection comes from env (`PGTT_GUI_CONTROL_DSN`); it is never stored in the DB. On first run with no users, Studio prints/serves a **one-time admin setup** flow (create the first Admin). The Control DB may itself be one of the registered installations (if it also runs pg_timetable).

---

## 6. Security model

- **AuthN:** local email + bcrypt; server-side sessions (random token, only its SHA-256 stored), `HttpOnly` + `Secure` cookie, configurable TTL. `Provider` interface keeps OIDC/SSO a drop-in for later (mirrors the finance app's auth manager).
- **AuthZ (RBAC):**
  - **Viewer** — read chains, tasks, runs, logs, audit, live state.
  - **Operator** — Viewer + run/stop, pause/resume, enable/disable.
  - **Admin** — Operator + create/edit/delete chains & tasks, manage installations, manage users.
  - Phase 2: per-installation grants (a user can be Operator on staging but Viewer on prod).
- **Credentials at rest:** target DSNs encrypted with **AES-GCM**; key from `PGTT_GUI_SECRET` (env/secret-manager, never in DB). Rotating the key re-encrypts on next save.
- **Least privilege on targets:** document a recommended role for Studio's connections — `USAGE` on the `timetable` schema, `SELECT/INSERT/UPDATE/DELETE` on its tables, `EXECUTE` on its functions. No superuser, no DDL needed.
- **Attribution:** every write sets `application_name='pgtt_gui:<email>'` (visible in `pg_stat_activity` and pg_timetable's own logs) **and** records a `gui_audit` row.
- **Transport:** TLS expected in front (reverse proxy or built-in); secure-cookie + HSTS toggles via env.
- **Guardrails:** destructive actions (delete chain, delete installation) require Admin + typed confirmation; "run now" on a prod-tagged installation shows a confirm step.

---

## 7. HTTP API (REST/JSON — same conventions as the reference)

Handlers named `handleXxx`, responses via `writeJSON` / `httpError` with correlation IDs. Installation-scoped routes carry `{inst}`.

```
GET  /health                                   liveness (no auth)
POST /api/auth/login                            local login → session
POST /api/auth/logout
GET  /api/me                                    current user + role

# Registry & admin (Admin)
GET    /api/installations                       list (+ live health badge)
POST   /api/installations                       register (encrypts DSN)
PATCH  /api/installations/{inst}
DELETE /api/installations/{inst}
POST   /api/installations/{inst}/test           connect + detect schema + version
GET    /api/users  · POST /api/users  · PATCH /api/users/{id}     (Admin)

# Per-installation reads (Viewer+)
GET  /api/installations/{inst}/overview         counts, next runs, health, workers
GET  /api/installations/{inst}/chains           list (filter/sort/paginate)
GET  /api/installations/{inst}/chains/{id}      chain + tasks + params (pipeline payload)
GET  /api/installations/{inst}/chains/{id}/next-runs?n=5
GET  /api/installations/{inst}/runs             execution_log (filters: chain, client, status, time)
GET  /api/installations/{inst}/runs/{txid}      one execution detail (+ output)
GET  /api/installations/{inst}/logs             timetable.log (filters: level, client, time, text)
GET  /api/installations/{inst}/live             active_session + active_chain
GET  /api/installations/{inst}/search?...       unified audit search
GET  /api/installations/{inst}/builtins         BUILTIN metadata (for forms)

# Operations (Operator+)
POST /api/installations/{inst}/chains/{id}/run    notify_chain_start | worker /startchain
POST /api/installations/{inst}/chains/{id}/stop   notify_chain_stop  | worker /stopchain
POST /api/installations/{inst}/chains/{id}/pause  resume/pause (live toggle)

# Authoring (Admin)
POST   /api/installations/{inst}/chains           create (add_job for quick; full insert otherwise)
PATCH  /api/installations/{inst}/chains/{id}       edit chain fields (incl. on_error, cron…)
DELETE /api/installations/{inst}/chains/{id}
POST   /api/installations/{inst}/chains/{id}/tasks add/reorder/edit task; param CRUD
POST   /api/installations/{inst}/cron/validate     validate run_at via ::timetable.cron + preview
POST   /api/installations/{inst}/import            YAML job import
GET    /api/installations/{inst}/chains/{id}/export?format=yaml
```

**Cron validation/preview** is interesting: validate by casting to the DB's own domain — `SELECT $1::timetable.cron` — so the rules always match the target's pg_timetable version. Next-run *preview* is computed in Go (standard 5-field cron + `@every/@after/@reboot` handling); the worker remains authoritative for actual firing.

---

## 8. Frontend & visualization

Stack mirrors the reference: **React 18 + TypeScript (strict) + Vite + TanStack Query + AG-Grid + ECharts + custom CSS tokens + custom i18n (EN/DE)**. Added pieces:

- **Code editor** for `SQL`/`PROGRAM` commands: CodeMirror 6 (lighter than Monaco) with SQL highlighting.
- **Cron builder**: field-by-field builder + raw input, "explain in words", and a live **next-5-runs** preview (server-computed). Understands `@every/@after/@reboot`.
- **Global installation switcher** in the top bar — almost every screen is scoped to the selected installation; the Dashboard aggregates across all.

### Visualizing chains (the headline feature)

Because chains are **linear**, the right metaphor is a **pipeline/stepper**, not a node graph:

1. **Chain pipeline** — ordered task cards (icon per `kind`), each showing command preview, params, `run_as`, flags (`autonomous`, `ignore_error`, `timeout`). Edges annotate the error policy ("on error → stop" vs "continue (ignore_error)"). A box around contiguous non-`autonomous` steps shows the **single transaction**; `autonomous`/`PROGRAM`/`BUILTIN` steps are marked "cannot roll back". The chain's `on_error` SQL is shown as a side branch.
2. **Schedule view** — cron decoded to words + next runs + a **week heatmap** of fire times; flags overlaps/storms.
3. **Run timeline (Gantt)** — ECharts custom series over `execution_log`: one bar per execution (`last_run`→`finished`), colored by `returncode` (success / error / running / crashed = no `finished`), grouped by chain; click → run detail with full `output`.
4. **Status calendar / heatmap** — success vs failure counts per chain per day (GitHub-style).
5. **Live activity** — workers online (`active_session`) and chains running now (`active_chain`), auto-refreshing.
6. **System map** — the one genuine graph: an ECharts graph/Sankey linking **workers (`client_name`) ↔ chains they serve ↔ external databases** touched (`task.database_connection`). Answers "what runs where".

> Every graph and chart — the question it answers, data source, SQL sketch, chart type, and the screen it lives on — is catalogued in **charts_spec.md**.

---

## 9. Search & audit

Three sources, one search UI (source toggle + saved searches + CSV export):

- **Execution audit** (`timetable.execution_log`) — the operational record: per-task `command`, `output`, `returncode`, timing, `params`, `client_name`. Filters: chain, task, client, status, time range; text match on `command`/`output`.
- **Worker log** (`timetable.log`) — `log_level`, `message`, `message_data` jsonb, client, time.
- **GUI audit** (`timetable_gui.gui_audit`) — who did what in Studio.

Implementation notes: `execution_log` can be **large**. All queries are **time-bounded + server-paginated** with sensible defaults. Text search uses `ILIKE` by default and **`pg_trgm`** (with an advisory, optional helper index) when available — Studio detects the extension and degrades gracefully; it never creates indexes on the user's schema without an explicit Admin "optimize" action. Surface a **retention helper** (the docs already suggest `@reboot TRUNCATE timetable.log`) and let Admins see table sizes.

---

## 10. Repository layout & conventions

Mirrors `cybertec_finance_planning`:

```
gui_pg_timetable/
├── backend/
│   ├── go.mod                      # Go 1.25, pgx/v5, x/crypto, robfig/cron, modernc-free
│   ├── cmd/
│   │   ├── server/main.go          # → builds to bin/pgtt_gui: HTTP server, env, bootstraps timetable_gui
│   │   └── demoseed/main.go        # seed a demo installation + sample chains
│   └── internal/
│       ├── api/      router.go errors.go *_handlers.go doc.go
│       ├── auth/     provider.go local.go session.go rbac.go (oidc.go later)
│       ├── control/  bootstrap.go registry.go users.go audit.go search_meta.go
│       ├── timetable/chains.go tasks.go params.go runs.go logs.go live.go cron.go builtins.go ops.go worker_api.go
│       ├── db/        pool.go dsn.go health.go
│       └── crypto/    aesgcm.go
├── frontend/                       # React + TS + Vite (same as reference)
│   ├── src/ (App.tsx api.ts types.ts i18n*.ts components/*)
│   └── vite.config.ts
├── sql/                            # timetable_gui DDL, idempotent, modular (00_…99_)
│   ├── main.sql 00_schema.sql 01_users.sql 02_installations.sql 03_audit.sql 04_search.sql
├── scripts/   docker-initdb.sh  pre-commit.sh
├── compile.sh  reset.sh  Makefile
├── Dockerfile  docker-compose.yml  docker-compose.dev.yml  .env.example
└── README.md CONCEPT.md build_plan.md gui_spec.md
```

**Conventions** (from the reference): `snake_case.go` filenames; `handleSnakeCase` handlers returning `http.HandlerFunc`; `writeJSON` / `httpError(w,r,err,status,hint)` with correlation IDs; inline parameterized SQL via `pgx` (no ORM); each package has `doc.go`; `gofmt` + `go vet` + `tsc --noEmit` in a pre-commit hook; env-var config with `envOr` defaults.

**Notable deviation (intentional):** the reference serves `frontend/dist/` from disk; Studio **embeds the built UI via `go:embed`** so the whole product ships as one binary/one image — a better fit for "full Dockerfile support" and self-hosting. A `FRONTEND_DIST` override keeps hot-reload dev ergonomics.

---

## 11. Packaging & Docker

- **Multi-stage `Dockerfile`:** (1) `node` builds the frontend → `dist/`; (2) `golang` builds a static `CGO_ENABLED=0` binary with the UI embedded; (3) final `gcr.io/distroless/static` (or `scratch`) image — tiny, no shell.
- **`docker-compose.yml` (demo/quickstart):** `pgtt_gui` + a `postgres` with the `timetable` schema initialized + a `cybertecpostgresql/pg_timetable` **worker** container + a `demoseed` step that registers the local installation and creates sample chains. `docker compose up` → working demo with data.
- **Config via env** (`.env.example`): `ADDR`, `PGTT_GUI_CONTROL_DSN`, `PGTT_GUI_SECRET`, `AUTH_SESSION_TTL_HOURS`, `AUTH_COOKIE_SECURE`, `LOG_LEVEL`. Target DSNs are entered in the UI, never via env.
- **Health:** `/health` for container/orchestrator checks.

---

## 12. Key risks & decisions

| Topic | Decision / mitigation |
|---|---|
| **pg_timetable version drift** (v5 vs v6 schema differences) | Detect version + introspect `information_schema` on connect; feature-flag columns/functions that differ; prefer helper functions over raw INSERTs where possible. Maintain a compatibility matrix. |
| **`execution_log` volume** | Time-bounded, paginated queries; optional `pg_trgm` helper index via explicit Admin action; show table sizes + retention guidance. |
| **Cron preview correctness** | Validate via the DB's own `::timetable.cron` cast; compute preview in Go and label it "estimated — worker is authoritative". |
| **Connecting to many DBs safely** | Lazy, small, health-checked pools; per-installation circuit-breaker; encrypted DSNs; recommended least-privilege role documented. |
| **Custom schema names** | `schema_name` per installation; all queries are schema-qualified (never hardcode `timetable`). |
| **Worker reachability** | Worker REST is optional; all critical ops (run/stop) also work via DB NOTIFY so Studio is useful even when workers aren't HTTP-reachable. |
| **Multi-tenant blast radius** | Per-installation grants (Phase 2); prod tagging + confirm steps; full GUI audit. |

See **build_plan.md** for the phased delivery roadmap and **gui_spec.md** for screen-level detail.
