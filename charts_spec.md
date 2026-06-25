# pg_timetable Studio — Visualization & Analytics Specification

The catalog of every **graph** (structural — how things are built and related) and **chart** (quantitative — counts, trends, distributions). Pairs with CONCEPT §8 and gui_spec. All numbers come from the target's own tables; nothing is invented client-side.

---

## Principles

- **Aggregate in SQL, render in the browser.** Every trend/heatmap is a *bucketed* `date_trunc` aggregate, **time-bounded** by a range selector (24h / 7d / 30d / custom). We never ship raw `execution_log` rows to draw a line.
- **ECharts** for standard charts; **custom React + SVG** for the two bespoke views (chain build graph, system map). Both code-split and lazy-loaded, theme-aware (light/dark via tokens).
- **Every chart has empty / loading / error states** and, where sensible, **drill-down**: click a bar/slice/cell → the filtered Runs or Logs grid behind it.
- **Cross-installation ("All")**: the same aggregate fans out to each installation pool and is merged server-side; series are colored per installation.
- **Status derivation** (used everywhere): `returncode = 0` → success · `returncode <> 0` → failure · `finished IS NULL` and recent → running · `finished IS NULL` and stale → crashed/abandoned. (Note: a task with `ignore_error` may let the chain "succeed" while a step failed — we surface both the raw returncode and the chain outcome.)

---

## A. Structural graphs ("how a chain is built", and how things relate)

### G1 — Chain build graph (pipeline)  ·  *Chain detail · Viewer*
**Question:** how is this chain constructed and how does it behave on error?
**Source:** `chain` + `task` (ordered by `task_order`) + `parameter`.
**Render:** custom SVG. A **Schedule** start node (decoded `run_at`) → one **task node** per step (kind icon SQL/PROGRAM/BUILTIN, name, command preview, key params, `run_as`, badges for `autonomous`/`ignore_error`/`timeout`) → **End**. A drawn **transaction boundary** wraps contiguous non-`autonomous` SQL steps; `autonomous`/`PROGRAM`/`BUILTIN` nodes are tagged "no rollback". Edge labels show error policy ("on error → stop" vs "continue — ignore_error"). The chain's `on_error` SQL hangs off as a red side-branch.
```sql
SELECT t.task_id, t.task_order, t.task_name, t.kind, t.command,
       t.run_as, t.autonomous, t.ignore_error, t.timeout,
       p.order_id, p.value
FROM timetable.task t
LEFT JOIN timetable.parameter p USING (task_id)
WHERE t.chain_id = $1
ORDER BY t.task_order, p.order_id;
```

### G2 — System map  ·  *Installation overview / Map · Viewer*
**Question:** what runs where — which workers serve which chains, and which external databases do tasks touch?
**Source:** `chain.client_name`, `active_session.client_name`, `task.database_connection`.
**Render:** ECharts graph (force) or Sankey. Three node classes — **Workers** (`client_name`), **Chains**, **External DBs** (`database_connection`). Edges: worker→chain (routing), chain→external-db (a task connects out). NULL `client_name` ⇒ an "any worker" hub.
```sql
SELECT c.chain_id, c.chain_name, c.client_name,
       array_agg(DISTINCT t.database_connection)
         FILTER (WHERE t.database_connection IS NOT NULL) AS ext_dbs
FROM timetable.chain c LEFT JOIN timetable.task t USING (chain_id)
GROUP BY c.chain_id;   -- workers come from active_session
```

### G3 — Schedule timeline (Gantt of upcoming runs)  ·  *Schedule view · Viewer*
**Question:** what is about to fire, and what overlaps?
**Source:** `run_at` of live chains, expanded to next-N fire times **in Go** (labeled "estimated").
**Render:** horizontal timeline lanes per chain; collision/storm highlighting (many chains in the same minute; `exclusive_execution` clashes).

---

## B. Analytics charts ("number of tasks, executions, failures, whatever")

> Range-aware; default 7d. Each lists the question, source SQL sketch, chart type, home screen.

### C1 — KPI stat cards  ·  *Dashboard*
Live / paused / on-demand chains · runs (range) · failures (range) · success rate % · workers online. Big number + sparkline + delta vs previous period.
```sql
-- chains by state
SELECT count(*) FILTER (WHERE live) AS live,
       count(*) FILTER (WHERE NOT live) AS paused,
       count(*) FILTER (WHERE run_at IS NULL) AS on_demand
FROM timetable.chain;
```

### C2 — Tasks per chain  ·  *Chains analytics*  → **"number of tasks"**
Top chains by step count + a distribution. Horizontal bar (top 15) + histogram.
```sql
SELECT c.chain_name, count(t.task_id) AS tasks
FROM timetable.chain c LEFT JOIN timetable.task t USING (chain_id)
GROUP BY c.chain_id, c.chain_name ORDER BY tasks DESC;
```

### C3 — Tasks by kind  ·  *Chains analytics*
Share of SQL vs PROGRAM vs BUILTIN (and, for BUILTIN, which built-ins). Donut + drill to a BUILTIN breakdown.
```sql
SELECT kind, count(*) FROM timetable.task GROUP BY kind;
-- builtin breakdown: GROUP BY command WHERE kind='BUILTIN'
```

### C4 — Executions over time  ·  *Dashboard / Runs*  → **"executions"**
Volume trend, split success / failure / running. Stacked area (or bars), bucketed.
```sql
SELECT date_trunc($bucket, last_run) AS t,
       count(*) FILTER (WHERE returncode = 0)  AS ok,
       count(*) FILTER (WHERE returncode <> 0) AS failed,
       count(*) FILTER (WHERE finished IS NULL) AS running
FROM timetable.execution_log
WHERE last_run >= now() - $range::interval
GROUP BY 1 ORDER BY 1;
```

### C5 — Failures & failure-rate  ·  *Dashboard / Runs*  → **"failures"**
Combo: failure **count** bars + failure **rate %** line on a second axis.
```sql
SELECT date_trunc($bucket, last_run) AS t,
       count(*) FILTER (WHERE returncode <> 0) AS failures,
       round(100.0 * count(*) FILTER (WHERE returncode <> 0) / nullif(count(*),0), 1) AS rate
FROM timetable.execution_log WHERE last_run >= now() - $range::interval
GROUP BY 1 ORDER BY 1;
```

### C6 — Outcome breakdown  ·  *Dashboard*
Success / failure / running / ignored-error split for the range. Donut or single stacked bar.

### C7 — Top failing chains  ·  *Dashboard / Chains analytics*
Ranked bar: failures (and rate) per chain. Click → that chain's failed runs.
```sql
SELECT el.chain_id, coalesce(c.chain_name, '#'||el.chain_id) AS name,
       count(*) FILTER (WHERE returncode <> 0) AS failures, count(*) AS total
FROM timetable.execution_log el
LEFT JOIN timetable.chain c USING (chain_id)
WHERE el.last_run >= now() - $range::interval
GROUP BY el.chain_id, c.chain_name
ORDER BY failures DESC LIMIT 10;
```

### C8 — Execution duration distribution  ·  *Runs / Chain detail*
Histogram of `finished − last_run` with **p50 / p95 / p99** markers.
```sql
SELECT percentile_cont(ARRAY[0.5,0.95,0.99]) WITHIN GROUP (
         ORDER BY extract(epoch FROM (finished - last_run))) AS pcts
FROM timetable.execution_log
WHERE finished IS NOT NULL AND last_run >= now() - $range::interval;
```

### C9 — Slowest chains / tasks  ·  *Chains analytics*
Ranked bar by p95 duration; spot the long poles.

### C10 — Run calendar heatmap  ·  *Dashboard*
GitHub-style: executions per day, cell tinted by failure presence. ECharts calendar.
```sql
SELECT last_run::date AS day, count(*) AS total,
       count(*) FILTER (WHERE returncode <> 0) AS failed
FROM timetable.execution_log
WHERE last_run >= now() - interval '12 weeks' GROUP BY 1;
```

### C11 — Schedule heatmap (when chains fire)  ·  *Schedule view*
7 × 24 grid (weekday × hour) of scheduled fire density, from cron expansion in Go. Reveals 02:00 storms.

### C12 — Worker throughput & uptime  ·  *Live / Map*
Executions per `client_name` over time (stacked area) + current uptime from `active_session`.
```sql
SELECT client_name, date_trunc($bucket, last_run) AS t, count(*)
FROM timetable.execution_log WHERE last_run >= now() - $range::interval
GROUP BY 1, 2 ORDER BY 2;
```

### C13 — Log level breakdown  ·  *Logs*
Counts by `log_level` over time (stacked) — watch ERROR/PANIC spikes.
```sql
SELECT date_trunc($bucket, ts) AS t, log_level, count(*)
FROM timetable.log WHERE ts >= now() - $range::interval GROUP BY 1,2;
```

### C14 — Run outcome timeline (Gantt)  ·  *Runs / Chain detail*
One bar per execution (`last_run`→`finished`), colored by status, lanes per chain; the operational "what actually happened" view. (M6.)

---

## C. Where the visuals live (per screen)

| Screen | Visuals |
|---|---|
| **Dashboard** | C1 KPIs · C4 executions · C5 failures+rate · C6 outcome · C7 top failing · C10 calendar · workers strip |
| **Chains analytics** (new sub-tab) | C2 tasks/chain · C3 tasks by kind · C7 top failing · C9 slowest |
| **Chain detail** | G1 build graph · C8 duration · C14 outcome timeline (this chain) · per-chain sparkline |
| **Runs** | C4 · C5 · C8 · C14 (contextual to active filters) |
| **Live / Map** | G2 system map · C12 worker throughput |
| **Schedule** | G3 timeline · C11 schedule heatmap |
| **Logs** | C13 log-level breakdown |

---

## D. Data contract (analytics endpoints)

Compact, range-parameterized aggregate endpoints (never raw rows):

```
GET /api/installations/{inst}/analytics/kpis?range=7d
GET /api/installations/{inst}/analytics/executions?range=7d&bucket=hour      # C4/C5
GET /api/installations/{inst}/analytics/outcomes?range=7d                    # C6
GET /api/installations/{inst}/analytics/top-failing?range=7d&limit=10        # C7
GET /api/installations/{inst}/analytics/durations?range=7d&by=chain          # C8/C9
GET /api/installations/{inst}/analytics/calendar?weeks=12                    # C10
GET /api/installations/{inst}/analytics/tasks?by=kind|chain                  # C2/C3
GET /api/installations/{inst}/analytics/schedule-heatmap                     # C11 (Go cron expand)
GET /api/installations/{inst}/analytics/workers?range=7d                     # C12
GET /api/installations/{inst}/analytics/log-levels?range=7d&bucket=hour      # C13
GET /api/installations/{inst}/chains/{id}/graph                              # G1
GET /api/installations/{inst}/map                                            # G2
# range=all → fan-out across installations, merge, color per installation
```

Each returns `{ buckets:[...], series:[{name,color,data:[...]}], meta:{range,bucket,tz} }`. Times carry the **PostgreSQL server time zone** label (cron is scheduled there).

---

## E. Phasing (ties to build_plan)

- **M2** (read-only): C1, C2, C3, C4, C5, C6, C7, C10 + **G1 chain build graph** — the dashboard + chain-detail visuals that make the tool immediately compelling.
- **M6** (deep viz): C8, C9, C11, C12, C13, C14 + **G2 system map**, **G3 schedule timeline** — Gantt, calendars, heatmaps, percentiles, the map.

---

## F. Performance & safety

- All history aggregates are **time-bounded + bucketed**; the range selector caps the window. No unbounded scans of `execution_log`.
- Detect `pg_trgm`; offer an optional Admin "optimize" (helper index on `execution_log(last_run)` / a trigram index on `output`) — never auto-DDL the user's schema.
- Charts poll on a sane interval (Live = seconds; analytics = on range change / manual refresh), and are cancelled on unmount via TanStack Query.
