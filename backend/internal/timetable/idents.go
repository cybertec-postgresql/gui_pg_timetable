package timetable

import "github.com/jackc/pgx/v5"

// tbl returns a safely double-quoted, schema-qualified table identifier, e.g.
// tbl("timetable", "chain") → `"timetable"."chain"`. Using this everywhere keeps
// the per-installation schema name from ever being a SQL-injection vector.
func tbl(schema, table string) string {
	return pgx.Identifier{schema, table}.Sanitize()
}
