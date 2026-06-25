package control

import (
	"encoding/json"
	"testing"
)

func TestSavedSearchRoundTrip(t *testing.T) {
	s, ctx := testStore(t)
	if err := s.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	uid, _ := s.CreateUser(ctx, "searcher@example.com", "", "viewer", "pw12345678")
	other, _ := s.CreateUser(ctx, "other@example.com", "", "viewer", "pw12345678")

	id, err := s.CreateSavedSearch(ctx, uid, "failed execs", json.RawMessage(`{"source":"exec","status":"failed","range":"7d"}`))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	list, err := s.ListSavedSearches(ctx, uid)
	if err != nil || len(list) != 1 || list[0].Name != "failed execs" {
		t.Fatalf("list: %+v err=%v", list, err)
	}
	var p map[string]string
	if err := json.Unmarshal(list[0].Query, &p); err != nil || p["status"] != "failed" {
		t.Fatalf("query round-trip: %v err=%v", p, err)
	}

	// ownership: another user neither sees nor can delete it
	if l, _ := s.ListSavedSearches(ctx, other); len(l) != 0 {
		t.Fatalf("isolation: other user sees %d", len(l))
	}
	if ok, _ := s.DeleteSavedSearch(ctx, other, id); ok {
		t.Fatal("other user must not delete someone else's saved search")
	}

	// owner deletes
	if ok, err := s.DeleteSavedSearch(ctx, uid, id); err != nil || !ok {
		t.Fatalf("owner delete: ok=%v err=%v", ok, err)
	}
	if l, _ := s.ListSavedSearches(ctx, uid); len(l) != 0 {
		t.Fatalf("after delete: %d remain", len(l))
	}
}
