-- GUI audit: what Studio users did (distinct from pg_timetable's execution_log).

CREATE TABLE IF NOT EXISTS timetable_gui.gui_audit (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ts              timestamptz NOT NULL DEFAULT now(),
    user_id         bigint,
    user_email      text,
    installation_id bigint,
    action          text NOT NULL,      -- e.g. 'chain.create', 'chain.run', 'task.update'
    target_kind     text,               -- 'chain' | 'task' | 'installation' | 'user'
    target_id       text,
    summary         text,
    detail          jsonb,              -- before/after, parameters, etc.
    ip              inet
);

CREATE INDEX IF NOT EXISTS gui_audit_ts_idx ON timetable_gui.gui_audit (ts DESC);
CREATE INDEX IF NOT EXISTS gui_audit_inst_idx ON timetable_gui.gui_audit (installation_id, ts DESC);
