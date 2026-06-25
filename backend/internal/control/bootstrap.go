package control

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"
)

// ddlFS holds the timetable_gui DDL. Only the numbered files are embedded; the
// psql entry point (main.sql) uses \ir includes and is excluded on purpose.
//
//go:embed sql/0*.sql
var ddlFS embed.FS

// Bootstrap applies the timetable_gui DDL idempotently, in a single
// transaction. It is safe to run on every startup. Each file is sent via the
// simple query protocol so multi-statement files execute as written.
func (s *Store) Bootstrap(ctx context.Context) error {
	entries, err := fs.ReadDir(ddlFS, "sql")
	if err != nil {
		return fmt.Errorf("read embedded ddl: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names) // 00_, 01_, ... apply in dependency order

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin bootstrap: %w", err)
	}
	defer tx.Rollback(ctx)

	for _, name := range names {
		stmt, err := ddlFS.ReadFile("sql/" + name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, string(stmt), pgx.QueryExecModeSimpleProtocol); err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
	}
	return tx.Commit(ctx)
}
