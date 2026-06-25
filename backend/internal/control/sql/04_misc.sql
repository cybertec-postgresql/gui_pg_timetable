-- Saved searches and key/value settings.

CREATE TABLE IF NOT EXISTS timetable_gui.saved_search (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    bigint REFERENCES timetable_gui.app_user (id) ON DELETE CASCADE,
    name       text NOT NULL,
    scope      text,           -- 'executions' | 'logs' | 'gui_audit'
    query      jsonb NOT NULL,
    shared     boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS saved_search_user_idx ON timetable_gui.saved_search (user_id);

CREATE TABLE IF NOT EXISTS timetable_gui.setting (
    key   text PRIMARY KEY,
    value jsonb NOT NULL
);
