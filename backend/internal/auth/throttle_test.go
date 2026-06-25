package auth

import "testing"

func TestLoginThrottle(t *testing.T) {
	th := newLoginThrottle()
	if th.blocked("a@b.c") {
		t.Fatal("fresh key should not be blocked")
	}
	for i := 0; i < maxLoginFailures; i++ {
		th.fail("a@b.c")
	}
	if !th.blocked("a@b.c") {
		t.Fatalf("expected blocked after %d failures", maxLoginFailures)
	}
	if th.blocked("other@b.c") {
		t.Fatal("a different key must not be affected")
	}
	th.clear("a@b.c")
	if th.blocked("a@b.c") {
		t.Fatal("clear should unblock after a successful login")
	}
}

func TestRoleMax(t *testing.T) {
	cases := []struct{ a, b, want Role }{
		{RoleViewer, RoleOperator, RoleOperator},
		{RoleOperator, RoleViewer, RoleOperator},
		{RoleAdmin, RoleOperator, RoleAdmin},
		{RoleViewer, RoleAdmin, RoleAdmin},
		{RoleViewer, RoleViewer, RoleViewer},
	}
	for _, c := range cases {
		if got := Max(c.a, c.b); got != c.want {
			t.Errorf("Max(%s, %s) = %s, want %s", c.a, c.b, got, c.want)
		}
	}
}
