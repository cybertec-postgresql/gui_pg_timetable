package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
)

func testManager(t *testing.T) (*Manager, *control.Store, context.Context) {
	t.Helper()
	dsn := os.Getenv("PGTT_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGTT_TEST_DSN to run auth integration tests")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS timetable_gui CASCADE"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	store := control.NewStore(pool, "test-secret")
	if err := store.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return NewManager(store, time.Hour, false), store, ctx
}

func TestSetupLoginResolveLogout(t *testing.T) {
	m, _, ctx := testManager(t)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/setup", nil)

	rec := httptest.NewRecorder()
	u, err := m.Setup(ctx, rec, req, "admin@example.com", "Admin", "s3cr3t")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if u.Role != RoleAdmin {
		t.Fatalf("role = %q, want admin", u.Role)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("setup set no session cookie")
	}

	// Setup is one-time.
	if _, err := m.Setup(ctx, httptest.NewRecorder(), req, "x@y.z", "X", "pw"); err != ErrSetupClosed {
		t.Fatalf("second setup err = %v, want ErrSetupClosed", err)
	}

	// Resolve with the issued cookie returns the user.
	rr := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	for _, c := range cookies {
		rr.AddCookie(c)
	}
	got, err := m.Resolve(rr)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got.Email != "admin@example.com" {
		t.Fatalf("resolved %q", got.Email)
	}

	// Wrong password is rejected.
	if _, err := m.Login(ctx, httptest.NewRecorder(), req, "admin@example.com", "nope"); err != ErrInvalidCredentials {
		t.Fatalf("bad login err = %v, want ErrInvalidCredentials", err)
	}

	// Correct login (case-insensitive email) issues a session; logout kills it.
	lrec := httptest.NewRecorder()
	if _, err := m.Login(ctx, lrec, req, "ADMIN@example.com", "s3cr3t"); err != nil {
		t.Fatalf("login: %v", err)
	}
	loginCookies := lrec.Result().Cookies()

	lreq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	for _, c := range loginCookies {
		lreq.AddCookie(c)
	}
	m.Logout(ctx, httptest.NewRecorder(), lreq)

	rr2 := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	for _, c := range loginCookies {
		rr2.AddCookie(c)
	}
	if _, err := m.Resolve(rr2); err != ErrUnauthenticated {
		t.Fatalf("resolve after logout err = %v, want ErrUnauthenticated", err)
	}
}

func TestSessionExpiry(t *testing.T) {
	m, store, ctx := testManager(t)
	_ = m
	id, err := store.CreateUser(ctx, "u@example.com", "U", "viewer", "pw")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	hash := hashToken("expired-token")
	if err := store.CreateSession(ctx, hash, id, time.Now().Add(-time.Minute), "", ""); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := store.SessionUser(ctx, hash); err == nil {
		t.Fatal("expired session should not resolve")
	}
}
