-- Failure alerting: notification channels, the fired-alert feed, and a
-- per-installation watermark so the poller only alerts on NEW failures.

CREATE TABLE IF NOT EXISTS timetable_gui.alert_channel (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL,
    kind       text NOT NULL DEFAULT 'webhook',   -- 'webhook' | 'slack'
    target     text NOT NULL,                     -- delivery URL
    enabled    boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS timetable_gui.alert (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    installation_id bigint REFERENCES timetable_gui.installation (id) ON DELETE CASCADE,
    chain_id        bigint,
    chain_name      text,
    task_name       text,
    txid            bigint,
    return_code     integer,
    occurred_at     timestamptz NOT NULL,
    message         text NOT NULL,
    delivered       boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS alert_created_idx ON timetable_gui.alert (created_at DESC);

-- Watermark: the newest execution we've already alerted on, per installation.
CREATE TABLE IF NOT EXISTS timetable_gui.alert_state (
    installation_id bigint PRIMARY KEY REFERENCES timetable_gui.installation (id) ON DELETE CASCADE,
    last_seen       timestamptz NOT NULL
);
