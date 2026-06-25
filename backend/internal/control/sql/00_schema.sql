-- pg_timetable Studio control schema.
-- This is the ONLY schema Studio owns and creates. It is bootstrapped
-- idempotently at startup in the control database. It never touches a
-- target installation's `timetable` schema.

CREATE SCHEMA IF NOT EXISTS timetable_gui;

COMMENT ON SCHEMA timetable_gui IS 'pg_timetable Studio: installation registry, users, audit.';
