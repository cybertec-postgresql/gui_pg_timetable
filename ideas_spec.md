# pg_timetable Studio — Advanced features & ideas (stretch backlog)

Curated, **pg_timetable-specific** ideas beyond the core M0–M9 plan. Each is tagged for honesty about effort:

- `[adjacent]` — small extension of planned work, do it alongside the relevant milestone.
- `[later]` — worthwhile post-v1.
- `[exploratory]` — promising but needs validation; may not be feasible cleanly.

Visualization items extend **charts_spec.md**; wizards extend **builder_spec.md**.

---

## A. More visualization

1. **Live run playback** `[adjacent]` — animate the pipeline (`G1`) as a chain runs: each step shows done / running / queued in near-real-time by polling `active_chain` + `execution_log`, with elapsed time and the current step. Replay any *past* run from `execution_log` per-task timing. Turns the static graph into a film of the run. *(Mocked below.)*
2. **"Why didn't it run?" doctor** is in §B, but its output is also a visualization — a diagnostic readout. *(Mocked below.)*
3. **Run diff** `[later]` — compare two executions of the same chain: per-step timing, returncode, and output diff. Answers "why was last night 3× slower?"
4. **Step failure heatmap** `[adjacent]` — within a chain, failures per task (`execution_log` grouped by `task_id`). Find the flaky step instantly.
5. **Schedule load forecast / collision radar** `[later]` — project the next 24–48 h of fires across all chains × workers from cron; plot concurrent-fire load against worker count; flag "02:00 storms" and `exclusive_execution` clashes. Capacity planning unique to schedulers.
6. **Worker topology & routing map** `[adjacent]` — extend `G2`: workers from `active_session` (load, last-seen), the chains each is eligible for (`client_name`), and **orphan chains** whose `client_name` matches no online worker (they will never run).
7. **Calendar / agenda view** `[later]` — month / week calendar of scheduled fires with density heat; click a slot to see what fires then.
8. **NOC wall mode** `[later]` — big-screen live view (workers, running chains, failure ticker, next-fire countdowns) for an ops monitor.
9. **Output intelligence** `[adjacent]` — detect tabular SQL output and render it as a table; highlight the PostgreSQL error + `SQLSTATE` in failed output; copy / download.
10. **Embeddable status badge** `[later]` — an SVG badge URL for a chain's last-run status (like CI badges) for wikis and READMEs.
11. **Cross-chain data lineage** `[exploratory]` — chains are independent, but in practice one feeds another. Infer likely links between chains touching the same tables (parse SQL / `pg_depend`) or let users declare soft dependencies; visualize as a graph. An analysis aid, not real scheduling deps — label it clearly.

---

## B. Wizards

1. **"Why didn't it run?" doctor** `[adjacent]` — pick a chain that should have run; Studio checks, in order: is it `live`? was it due (cron vs last `execution_log`)? is a worker matching `client_name` online? is `max_instances` free? is an `exclusive_execution` chain blocking? did the last run fail? → a plain verdict + one-click fix. The single most valuable pg_timetable diagnostic. *(Mocked below.)*
2. **New-chain wizard (goal-first)** `[adjacent]` — choose a goal (backup, cleanup, ETL, refresh, report, notify) → template → schedule → worker → error handling → review + test run. Starts from intent, not from the schema.
3. **Migration wizard** `[later]` — import jobs from **pgAgent**, **crontab**, or **pg_cron** into chains, with preview + diff. pg_timetable already documents migration; this makes it a few clicks. Best onboarding lever from other schedulers.
4. **Connect-installation wizard** `[adjacent]` — DSN → test → detect schema + version → **generate a least-privilege `GRANT` script** for Studio's role → register. Removes the "what privileges does it need?" friction entirely.
5. **Backup-job wizard** `[later]` — `pg_dump` / `pg_basebackup` as `PROGRAM` tasks with correct flags, a schedule, and a retention-cleanup step.
6. **SLA / freshness-monitor wizard** `[later]` — "this chain must succeed every day by 03:00" → builds a watcher chain + an alert.

---

## C. Power & ops

1. **Alerting & notifications** `[later]` — rules (chain failed · overran p95 × N · didn't run when due · worker offline · failure-rate spike) → email (dogfood the `SendMail` BUILTIN), webhook, or Slack.
2. **Config drift across installations** `[later]` — diff a chain (or all chains) between prod and staging; show schedule / step / parameter differences; promote with a reviewed diff. Real fleet management.
3. **Chain version history & revert** `[adjacent]` — from `gui_audit` before/after snapshots, show a chain's edit timeline and offer one-click revert. Git-for-jobs, free from the audit we already keep.
4. **Safe SQL sandbox / dry-run** `[exploratory]` — for SQL-only chains, run inside a transaction and roll back to preview effects (honest about `PROGRAM`/`BUILTIN` steps that can't be rolled back).
5. **Bulk & fleet ops** `[later]` — pause / resume / run across many chains or installations at once, with prod guardrails.
6. **Studio API + "chains as code"** `[later]` — a REST/CLI surface for Studio itself; YAML export/import as the GitOps unit (extends M7).
7. **Maintenance helpers** `[adjacent]` — an `execution_log` / `log` retention manager (show sizes, offer a built-in `@reboot` cleanup chain) and the `pg_trgm` "optimize" for search.

---

## Where to start

The two `[adjacent]` standouts — **live run playback** and the **run doctor** — give the most "wow" per unit effort and reuse data we already query (`active_chain`, `execution_log`, `active_session`, `chain`). Both are mocked in the conversation and slot naturally into M6 / M3 respectively.
