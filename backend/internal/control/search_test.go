package control

import "testing"

func TestSearchAudit(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	inst := int64(7)
	if err := s.Audit(ctx, AuditEntry{InstallationID: &inst, Action: "chain.run", Summary: "ran nightly-vacuum", UserEmail: "ops@example.com"}); err != nil {
		t.Fatalf("audit: %v", err)
	}

	rows, err := s.SearchAudit(ctx, &inst, "1 day", "vacuum", 50)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(rows) != 1 || rows[0].Action != "chain.run" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if none, _ := s.SearchAudit(ctx, &inst, "1 day", "zzz_nomatch", 50); len(none) != 0 {
		t.Fatalf("text filter: expected 0, got %d", len(none))
	}
	other := int64(8)
	if scoped, _ := s.SearchAudit(ctx, &other, "1 day", "", 50); len(scoped) != 0 {
		t.Fatalf("installation scope: expected 0, got %d", len(scoped))
	}
}
