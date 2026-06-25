package control

import (
	"context"
	"os"
	"testing"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
)

// testStore connects to PGTT_TEST_DSN, resets timetable_gui to a clean slate,
// and returns a Store. Tests skip when no test database is configured.
func testStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	dsn := os.Getenv("PGTT_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGTT_TEST_DSN to run control-schema integration tests")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS timetable_gui CASCADE"); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	return NewStore(pool, "test-secret"), ctx
}

func TestBootstrapIsIdempotent(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap #1: %v", err)
	}
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap #2 (idempotency): %v", err)
	}
	if n, err := s.CountUsers(ctx); err != nil || n != 0 {
		t.Fatalf("fresh schema: users=%d err=%v (want 0, nil)", n, err)
	}
}

func TestInstallationRoundTrip(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	const dsn = "host=db port=5432 user=scheduler dbname=timetable password=s3cr3t"
	id, err := s.CreateInstallation(ctx, NewInstallation{
		Name: "prod-eu", Slug: "prod-eu", DSN: dsn, Tags: []string{"prod"}, IsProd: true,
	})
	if err != nil {
		t.Fatalf("create installation: %v", err)
	}

	got, err := s.InstallationDSN(ctx, id)
	if err != nil {
		t.Fatalf("installation dsn: %v", err)
	}
	if got != dsn {
		t.Fatalf("dsn round-trip mismatch:\n got %q\nwant %q", got, dsn)
	}

	var cipher []byte
	if err := s.pool.QueryRow(ctx,
		"SELECT dsn_cipher FROM timetable_gui.installation WHERE id = $1", id).Scan(&cipher); err != nil {
		t.Fatalf("read cipher: %v", err)
	}
	if string(cipher) == dsn {
		t.Fatal("dsn stored in plaintext")
	}

	list, err := s.ListInstallations(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].Name != "prod-eu" || !list[0].IsProd || list[0].SchemaName != "timetable" {
		t.Fatalf("unexpected list result: %+v", list)
	}
}

func TestUserCreateAndLookup(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	id, err := s.CreateUser(ctx, "Admin@Example.com", "Admin", "admin", "pw")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	u, hash, err := s.UserByEmail(ctx, "admin@example.com") // case-insensitive match
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if u.ID != id || u.Role != "admin" || u.Email != "admin@example.com" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if hash == "" || hash == "pw" {
		t.Fatal("password not hashed")
	}
	if n, err := s.CountUsers(ctx); err != nil || n != 1 {
		t.Fatalf("count users = %d, err %v (want 1, nil)", n, err)
	}
}

func TestAuditInsert(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	err := s.Audit(ctx, AuditEntry{
		UserEmail:  "admin@example.com",
		Action:     "installation.create",
		TargetKind: "installation",
		TargetID:   "1",
		Summary:    "registered prod-eu",
		Detail:     map[string]any{"slug": "prod-eu"},
		IP:         "192.168.1.10",
	})
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	var n int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM timetable_gui.gui_audit").Scan(&n); err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if n != 1 {
		t.Fatalf("audit rows = %d, want 1", n)
	}
}
