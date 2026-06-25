package timetable

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Info summarizes a target installation's database and pg_timetable schema.
type Info struct {
	PostgresVersion string `json:"postgres_version"`
	SchemaName      string `json:"schema_name"`
	SchemaPresent   bool   `json:"schema_present"`
	Chains          int    `json:"chains"`
	Tasks           int    `json:"tasks"`
	Workers         int    `json:"workers"` // rows in active_session
	MigrationID     *int   `json:"migration_id,omitempty"`
}

// Introspect inspects the target: PostgreSQL version, whether the pg_timetable
// schema is present, and basic counts. The schema name is safely quoted, so it
// is never a SQL-injection vector.
func Introspect(ctx context.Context, pool *pgxpool.Pool, schema string) (Info, error) {
	if schema == "" {
		schema = "timetable"
	}
	info := Info{SchemaName: schema}

	if err := pool.QueryRow(ctx, "SELECT current_setting('server_version')").Scan(&info.PostgresVersion); err != nil {
		return info, err
	}

	var present *string
	chainName := pgx.Identifier{schema, "chain"}.Sanitize()
	if err := pool.QueryRow(ctx, "SELECT to_regclass($1)::text", chainName).Scan(&present); err != nil {
		return info, err
	}
	info.SchemaPresent = present != nil
	if !info.SchemaPresent {
		return info, nil
	}

	// Schema present → these core tables exist across supported versions.
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{schema, "chain"}.Sanitize()).Scan(&info.Chains)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{schema, "task"}.Sanitize()).Scan(&info.Tasks)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{schema, "active_session"}.Sanitize()).Scan(&info.Workers)

	// Optional schema-version proxy: latest migration id, if that table exists.
	var migPresent *string
	migName := pgx.Identifier{schema, "migration"}.Sanitize()
	if err := pool.QueryRow(ctx, "SELECT to_regclass($1)::text", migName).Scan(&migPresent); err == nil && migPresent != nil {
		var id *int
		if err := pool.QueryRow(ctx, "SELECT max(id) FROM "+pgx.Identifier{schema, "migration"}.Sanitize()).Scan(&id); err == nil {
			info.MigrationID = id
		}
	}
	return info, nil
}
