-- Apply the full timetable_gui control schema with psql:
--   psql "<control-dsn>" -f backend/internal/control/sql/main.sql
-- (The server bootstraps these idempotently at startup; this is for manual use.)

\ir 00_schema.sql
\ir 01_installations.sql
\ir 02_users.sql
\ir 03_audit.sql
\ir 04_misc.sql
