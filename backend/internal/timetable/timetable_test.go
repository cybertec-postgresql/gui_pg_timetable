package timetable

import (
	"context"
	"os"
	"testing"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	dsn := os.Getenv("PGTT_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGTT_TEST_DSN to run timetable integration tests")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool, ctx
}

func TestIntrospectSchemaPresent(t *testing.T) {
	pool, ctx := testPool(t)
	stmts := []string{
		`DROP SCHEMA IF EXISTS tt_introspect CASCADE`,
		`CREATE SCHEMA tt_introspect`,
		`CREATE TABLE tt_introspect.chain (chain_id bigint)`,
		`CREATE TABLE tt_introspect.task (task_id bigint)`,
		`CREATE TABLE tt_introspect.active_session (client_name text)`,
		`INSERT INTO tt_introspect.chain VALUES (1), (2), (3)`,
		`INSERT INTO tt_introspect.task VALUES (1), (2)`,
		`INSERT INTO tt_introspect.active_session VALUES ('worker001')`,
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("setup %q: %v", s, err)
		}
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS tt_introspect CASCADE") })

	info, err := Introspect(ctx, pool, "tt_introspect")
	if err != nil {
		t.Fatalf("introspect: %v", err)
	}
	if !info.SchemaPresent {
		t.Fatal("schema should be present")
	}
	if info.Chains != 3 || info.Tasks != 2 || info.Workers != 1 {
		t.Fatalf("counts chains=%d tasks=%d workers=%d, want 3/2/1", info.Chains, info.Tasks, info.Workers)
	}
	if info.PostgresVersion == "" {
		t.Fatal("postgres version empty")
	}
}

func TestIntrospectSchemaAbsent(t *testing.T) {
	pool, ctx := testPool(t)
	info, err := Introspect(ctx, pool, "definitely_not_here")
	if err != nil {
		t.Fatalf("introspect: %v", err)
	}
	if info.SchemaPresent {
		t.Fatal("schema should be absent")
	}
	if info.PostgresVersion == "" {
		t.Fatal("postgres version should still be reported")
	}
}

func TestClientsCacheAndEvict(t *testing.T) {
	dsn := os.Getenv("PGTT_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGTT_TEST_DSN")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS timetable_gui CASCADE"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	store := control.NewStore(pool, "test-secret")
	if err := store.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	id, err := store.CreateInstallation(ctx, control.NewInstallation{Name: "self", Slug: "self", DSN: dsn})
	if err != nil {
		t.Fatalf("create installation: %v", err)
	}

	clients := NewClients(store)
	defer clients.Close()
	p1, err := clients.Pool(ctx, id)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	p2, _ := clients.Pool(ctx, id)
	if p1 != p2 {
		t.Fatal("cached pool should be reused")
	}
	clients.Evict(id)
	p3, err := clients.Pool(ctx, id)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if p3 == p1 {
		t.Fatal("expected a fresh pool after evict")
	}
}
