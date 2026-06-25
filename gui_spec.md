# pg_timetable Studio — UX & Screen Specification

Screen-by-screen specification. Pairs with **CONCEPT.md** (architecture) and **build_plan.md** (phasing). Roles: **V**iewer / **O**perator / **A**dmin.

---

## App shell

```
┌───────────────────────────────────────────────────────────────────────────┐
│ [≡] pg_timetable Studio   [ Installation: ▼ prod-eu ● ]      🔍  🌐 EN/DE  ⌄ │  ← TopBar
├──────────────┬────────────────────────────────────────────────────────────┤
│ Dashboard    │                                                             │
│ Chains       │                                                             │
│ Runs         │                   << active view >>                         │
│ Logs         │                                                             │
│ Live         │                                                             │
│ Search       │                                                             │
│ ───────────  │                                                             │
│ Installations│                                                             │
│ Users     (A)│                                                             │
│ Settings  (A)│                                                             │
└──────────────┴────────────────────────────────────────────────────────────┘
```

- **Installation switcher** (TopBar) is the spine: Dashboard/Chains/Runs/Logs/Live/Search are **scoped to the selected installation**. A pinned **"All installations"** option drives the roll-up Dashboard and cross-installation Search. Each installation shows a color dot + live-health badge (🟢 worker online / 🟡 no worker reachable / 🔴 DB unreachable).
- **TopBar**: global search (⌘K), language (EN/DE), user menu (role, logout, theme).
- **Sidebar**: primary nav; Admin-only items badged `(A)`; current installation's color tints the active item.
- **Global states**: skeleton loaders; error banners surface `correlation_id`; offline/unreachable installation → inline retry, never a blank page.

---

## 1. Dashboard (V)

**Purpose:** "is everything OK?" at a glance.

- **All-installations roll-up** (when "All" selected): tiles per installation — chains live/paused/on-demand, runs today (ok/failed), workers online, last failure. Click → that installation's dashboard.
- **Per-installation:** KPI row (live chains · paused · on-demand · runs 24h · failures 24h · workers online); **Next runs** (next N scheduled, computed) ; **Recent failures** (last failed executions, click → run detail); **Activity sparkline** (executions/hour); **Workers** strip (from `active_session`).
- Empty state (no installations) → CTA "Register your first installation" (A).

---

## 2. Chains list (V)

**Purpose:** find and triage chains. AG-Grid.

Columns: `name` · **schedule** (cron decoded to words, raw on hover; `@every`/`@reboot` badges; "on-demand" if `run_at` NULL) · **state** (live / paused / on-demand) · **last run** (relative + status pill) · **next run** · `client_name` (worker) · `max_instances` · flags (exclusive 🔒, self-destruct 💥, has on_error) · task count.

- Row actions by role: **View** (V); **Run / Stop / Pause-Resume** (O); **Edit / Clone / Delete** (A).
- Toolbar: filter (state, client, kind-contains, text), saved views, bulk-select (O/A), "New chain" (A).
- Status pills: success (returncode 0), error (≠0), running (no `finished`), never-run.

---

## 3. Chain detail + pipeline (V)

**Purpose:** understand one chain completely.

**Header card:** name, state toggle (O), schedule (decoded + next runs), `client_name`, `max_instances`, `timeout`, `exclusive_execution`, `self_destruct`, and the **transaction note** ("all SQL tasks run in one transaction"). Actions: Run / Stop (O), Edit / Clone / Delete (A), Export YAML (A).

**Pipeline visualization** (the centerpiece):

```
   ┌───────── single transaction ─────────┐
   │  ① Download        ② CopyFromFile     │   ③ VACUUM (autonomous ⚠ no rollback)
   │  BUILTIN           BUILTIN            │   SQL
   │  fileurls:[…]      sql / filename     │   ↳ runs outside tx
   └──────────────┬────────────────────────┘
        on error ─┴─▶ stop chain      ··· ② has ignore_error → continue
   on_error SQL: SELECT alert('chain failed')        (side branch)
```

- One **card per task** in `task_order`: kind icon (SQL / PROGRAM / BUILTIN), `task_name`, command preview, key params, `run_as`, badges (`autonomous`, `ignore_error`, `timeout`).
- A drawn **transaction boundary** around contiguous non-`autonomous` SQL steps; `autonomous`/`PROGRAM`/`BUILTIN` steps marked "cannot roll back".
- Edge labels show **error policy** per step ("on error → stop" vs "continue — ignore_error").
- `on_error` SQL rendered as a labeled side branch.
- Click a task → **task drawer** (full command, all params pretty-printed, flags). In Edit mode this becomes the task editor (§7).
- Tabs on the detail page: **Pipeline** · **Runs** (this chain's executions) · **Schedule** (calendar/heatmap) · **YAML**.

---

## 4. Runs / execution audit (V)

**Purpose:** what ran, when, and what happened. Source: `execution_log`.

- Grid: time (`last_run`) · duration (`finished − last_run`, "running" if null) · chain · task · `kind` · **status** (returncode pill) · `client_name` · `txid` · output snippet.
- Filters: time range (default 24h), chain, task, client, status (ok/error/running/ignored), text in `command`/`output`.
- **Run detail drawer:** full `output` (monospace, copyable), `command`, `params`, returncode, pid, txid, timing, client. "Open chain" link.
- Export current filter → CSV. Save filter → Saved search.

---

## 5. Logs (V)

**Purpose:** worker-level log stream. Source: `timetable.log`.

- Grid: `ts` · `log_level` (color: DEBUG/NOTICE/INFO/ERROR/PANIC/USER) · `client_name` · `message` · `message_data` (expandable JSON).
- Filters: level (multi), client, text, time range; live-tail toggle (poll).

---

## 6. Live (V)

**Purpose:** what's happening right now. Sources: `active_session`, `active_chain`.

- **Workers** panel: each `active_session` (client_name, pids, started_at, uptime) + worker REST health when configured.
- **Running chains** panel: each `active_chain` (chain, client, started_at, elapsed) with **Stop** (O).
- Auto-refresh (configurable interval); subtle "updated Ns ago".

---

## 7. Chain Builder / editor (A)

> The full authoring design — on-ramps, edit-on-canvas, the kind-aware inspector, the schedule builder, and the validate / test-run / diff safety rails — lives in **builder_spec.md**.

**Purpose:** author without SQL. Entered via "New chain", "Edit", or "Quick job".

- **Quick job** mode (`add_job`): name, schedule (cron builder), one command (kind + editor), params, key toggles → one call. For the 80% simple case.
- **Full editor**:
  - **Chain settings** form: name, `run_at` (cron builder, see below), `client_name` (worker picker from known sessions), `max_instances`, `timeout`, `live`, `exclusive_execution`, `self_destruct`, `on_error` (SQL editor).
  - **Tasks** list: drag-to-reorder (→ `move_task_up/down` or `task_order` rewrite), add step, per-step **task editor**: `kind` select, `command` (CodeMirror for SQL/PROGRAM; BUILTIN → name picker), `run_as`, `database_connection`, `ignore_error`, `autonomous`, `timeout`, enable/disable (detach).
  - **Parameter editor**: schema-aware per BUILTIN (Sleep=number, SendMail=mail form, Download=urls+dest, Copy*=sql/filename/cmd/args, Log=any); SQL=ordered value array; PROGRAM=argv string list; raw-JSON escape hatch with validation.
- **Cron builder**: tabs for *Every N* (`@every`), *After start* (`@after`), *At reboot* (`@reboot`), and *Cron* (5 fields with helpers + raw). Live **"explain in words"** + **next 5 runs** (server preview, labeled "estimated; worker is authoritative"). Inline validation via `::timetable.cron`.
- Save = transaction; **diff preview** before write; unsaved-changes guard; every save audited.

---

## 8. Schedule view (V)

Per-chain and per-installation. Week **heatmap** of fire times (from cron), next-runs list, and **overlap/storm** warnings (many chains firing the same minute, or `exclusive_execution` chains colliding).

---

## 9. Search / audit (V)

**Purpose:** one box, all history.

- Source toggle: **Executions** (`execution_log`) · **Worker logs** (`log`) · **GUI audit** (`gui_audit`).
- Filters: time range, installation (incl. **All** → fan-out, capped + labeled), chain/client, status/level, text.
- Results grid adapts to source; row → detail drawer (run output / log entry / GUI action before-after).
- **Saved searches** (personal/shared); **CSV export**; an **Optimize** prompt (A) offering a `pg_trgm` helper index when text search is slow and the extension is present.

---

## 10. Installations admin (A)

- List with health, version (pg_timetable + PostgreSQL), chain count, tags, prod flag.
- Add/Edit form: name, color, tags, prod toggle, **connection** (host/port/db/user/password or full DSN), `schema_name` (default `timetable`), `default_client_name`, `worker_api_url`. **Test connection** before save (schema present? version? counts?).
- Delete (typed confirm) — removes registry entry + encrypted DSN only; never touches the target's data.
- Per-installation **grants** (Phase 2): assign users a role on this installation.

---

## 11. Users (A) & Settings (A)

- **Users:** list, create (email, name, global role), enable/disable, reset password; (Phase 2) per-installation grants; OIDC users surface here when SSO enabled.
- **Settings:** session TTL, secure-cookie/HSTS, default time range, retention guidance + table sizes, feature flags, theme defaults, encryption-key status (set / rotate hint), language default.

---

## Cross-cutting UX rules

- **Role gating** is visible: actions a user can't perform are hidden or disabled-with-tooltip, never silently failing.
- **Prod safety:** installations flagged *prod* require a confirm step for Run/Stop and typed confirmation for Delete/destructive edits.
- **Every mutation** → toast (success/fail with correlation_id) + a `gui_audit` row.
- **Time zones:** chains are scheduled at **PostgreSQL server time zone**; the UI always labels which TZ a time is in (server vs browser) to avoid the classic cron confusion.
- **Performance:** server-side pagination + time bounds on all history grids; lazy per-installation pools; ECharts/AG-Grid code-split and lazy-loaded.
- **Accessibility & i18n:** WCAG AA (contrast, keyboard, focus, 44px targets); EN/DE from day one; all strings via i18n.
- **Empty/error/loading:** every screen defines all three; unreachable installation shows inline retry with the underlying error + correlation_id, never a crash.
