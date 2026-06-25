package control

import "testing"

func TestUserManagement(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	id, err := s.CreateUser(ctx, "viewer@example.com", "Vic Viewer", "viewer", "pw12345678")
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	users, err := s.ListUsers(ctx)
	if err != nil || len(users) != 1 {
		t.Fatalf("list: users=%d err=%v", len(users), err)
	}
	if users[0].Email != "viewer@example.com" || users[0].Role != "viewer" || users[0].Disabled {
		t.Fatalf("unexpected user: %+v", users[0])
	}

	if err := s.SetUserRole(ctx, id, "operator"); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if err := s.SetUserDisabled(ctx, id, true); err != nil {
		t.Fatalf("set disabled: %v", err)
	}
	users, _ = s.ListUsers(ctx)
	if users[0].Role != "operator" || !users[0].Disabled {
		t.Fatalf("after update: %+v", users[0])
	}

	// The schema CHECK must reject an unknown role.
	if err := s.SetUserRole(ctx, id, "superadmin"); err == nil {
		t.Fatal("expected invalid role to be rejected")
	}
}
