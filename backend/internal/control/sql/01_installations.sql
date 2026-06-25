-- Registered pg_timetable deployments. The connection string is stored
-- encrypted (AES-256-GCM); see internal/crypto.

CREATE TABLE IF NOT EXISTS timetable_gui.installation (
    id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name                text NOT NULL UNIQUE,
    slug                text NOT NULL UNIQUE,
    color               text,
    tags                text[] NOT NULL DEFAULT '{}',
    dsn_cipher          bytea NOT NULL,
    dsn_nonce           bytea NOT NULL,
    schema_name         text NOT NULL DEFAULT 'timetable',
    default_client_name text,
    worker_api_url      text,
    read_only           boolean NOT NULL DEFAULT false,
    is_prod             boolean NOT NULL DEFAULT false,
    enabled             boolean NOT NULL DEFAULT true,
    created_at          timestamptz NOT NULL DEFAULT now(),
    created_by          bigint
);
