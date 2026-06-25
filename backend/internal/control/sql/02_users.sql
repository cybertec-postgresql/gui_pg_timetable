-- GUI users (local auth + RBAC) and server-side sessions.

CREATE TABLE IF NOT EXISTS timetable_gui.app_user (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email        text NOT NULL,
    display_name text,
    role         text NOT NULL DEFAULT 'viewer' CHECK (role IN ('viewer', 'operator', 'admin')),
    pw_hash      text,
    disabled     boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- Case-insensitive unique email without requiring the citext extension.
CREATE UNIQUE INDEX IF NOT EXISTS app_user_email_key
    ON timetable_gui.app_user (lower(email));

CREATE TABLE IF NOT EXISTS timetable_gui.session (
    token_hash bytea PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES timetable_gui.app_user (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    ip         inet,
    user_agent text
);

CREATE INDEX IF NOT EXISTS session_user_idx ON timetable_gui.session (user_id);
CREATE INDEX IF NOT EXISTS session_expires_idx ON timetable_gui.session (expires_at);

-- Optional per-installation role override (Phase 2): user x installation x role.
CREATE TABLE IF NOT EXISTS timetable_gui.installation_grant (
    user_id         bigint NOT NULL REFERENCES timetable_gui.app_user (id) ON DELETE CASCADE,
    installation_id bigint NOT NULL REFERENCES timetable_gui.installation (id) ON DELETE CASCADE,
    role            text NOT NULL CHECK (role IN ('viewer', 'operator', 'admin')),
    PRIMARY KEY (user_id, installation_id)
);
