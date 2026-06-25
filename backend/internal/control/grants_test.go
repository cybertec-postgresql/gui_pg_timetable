package control

import "testing"

func TestGrantsRoundTrip(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	uid, err := s.CreateUser(ctx, "grantee@example.com", "", "viewer", "pw12345678")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	id, err := s.CreateInstallation(ctx, NewInstallation{
		Name: "staging", Slug: "staging", DSN: "host=db port=5432 user=x dbname=y password=z",
	})
	if err != nil {
		t.Fatalf("create installation: %v", err)
	}

	if err := s.SetGrant(ctx, uid, id, "operator"); err != nil {
		t.Fatalf("set grant: %v", err)
	}
	// upsert on the (user, installation) PK changes the role
	if err := s.SetGrant(ctx, uid, id, "admin"); err != nil {
		t.Fatalf("upsert grant: %v", err)
	}

	m, err := s.GrantsForUser(ctx, uid)
	if err != nil || m[id] != "admin" {
		t.Fatalf("grants map: %v err=%v", m, err)
	}
	gs, err := s.ListGrants(ctx, uid)
	if err != nil || len(gs) != 1 || gs[0].InstallationName != "staging" || gs[0].Role != "admin" {
		t.Fatalf("list grants: %+v err=%v", gs, err)
	}

	if err := s.DeleteGrant(ctx, uid, id); err != nil {
		t.Fatalf("delete grant: %v", err)
	}
	if m, _ := s.GrantsForUser(ctx, uid); len(m) != 0 {
		t.Fatalf("expected no grants after delete, got %v", m)
	}
}
