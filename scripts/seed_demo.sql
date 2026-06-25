-- Sample chains for the dev harness, created via pg_timetable's own API.
-- Safe to run repeatedly (guarded by chain_name existence checks).

-- 1) Heartbeat: fires often and succeeds, so the dashboard has run data.
INSERT INTO timetable.chain (chain_name, run_at, live)
SELECT 'heartbeat', '@every 30 seconds', true
WHERE NOT EXISTS (SELECT 1 FROM timetable.chain WHERE chain_name = 'heartbeat');

INSERT INTO timetable.task (chain_id, task_order, task_name, kind, command)
SELECT c.chain_id, 10, 'tick', 'SQL', 'SELECT 1'
FROM timetable.chain c
WHERE c.chain_name = 'heartbeat'
  AND NOT EXISTS (SELECT 1 FROM timetable.task t WHERE t.chain_id = c.chain_id);

-- 2) Nightly VACUUM (scheduled, illustrative one-task chain).
SELECT timetable.add_job('nightly-vacuum', '0 2 * * *', 'VACUUM')
WHERE NOT EXISTS (SELECT 1 FROM timetable.chain WHERE chain_name = 'nightly-vacuum');

-- 3) A multi-step chain to exercise the pipeline view (BUILTIN -> SQL -> BUILTIN).
DO $$
DECLARE
    cid        bigint;
    t_announce bigint;
    t_cooldown bigint;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM timetable.chain WHERE chain_name = 'demo-etl') THEN
        INSERT INTO timetable.chain (chain_name, run_at, live, on_error)
        VALUES ('demo-etl', '@every 5 minutes', true, 'SELECT pg_notify(''etl'', ''chain failed'')')
        RETURNING chain_id INTO cid;

        INSERT INTO timetable.task (chain_id, task_order, task_name, kind, command)
        VALUES (cid, 10, 'announce', 'BUILTIN', 'Log')
        RETURNING task_id INTO t_announce;
        INSERT INTO timetable.parameter (task_id, order_id, value)
        VALUES (t_announce, 1, '"demo-etl started"'::jsonb);

        INSERT INTO timetable.task (chain_id, task_order, task_name, kind, command)
        VALUES (cid, 20, 'aggregate', 'SQL', 'SELECT count(*) FROM pg_class');

        INSERT INTO timetable.task (chain_id, task_order, task_name, kind, command, ignore_error)
        VALUES (cid, 30, 'cooldown', 'BUILTIN', 'Sleep', true)
        RETURNING task_id INTO t_cooldown;
        INSERT INTO timetable.parameter (task_id, order_id, value)
        VALUES (t_cooldown, 1, '2'::jsonb);
    END IF;
END $$;

-- 4) Flaky job: a real SQL task that genuinely errors ~30% of runs, so the
--    dashboard failure rate, "top failing chains", and the Runs status=failed
--    filter are driven by REAL worker executions — never injected mock rows.
INSERT INTO timetable.chain (chain_name, run_at, live)
SELECT 'flaky-report', '@every 1 minute', true
WHERE NOT EXISTS (SELECT 1 FROM timetable.chain WHERE chain_name = 'flaky-report');

INSERT INTO timetable.task (chain_id, task_order, task_name, kind, command)
SELECT c.chain_id, 10, 'maybe-fail', 'SQL',
       'DO $f$ BEGIN IF random() < 0.3 THEN RAISE EXCEPTION ''simulated downstream error''; END IF; END $f$;'
FROM timetable.chain c
WHERE c.chain_name = 'flaky-report'
  AND NOT EXISTS (SELECT 1 FROM timetable.task t WHERE t.chain_id = c.chain_id);
