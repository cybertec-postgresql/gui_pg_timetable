package control

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// SavedSearch is a user's named Search-view filter preset. The filter object is
// stored in the existing saved_search.query jsonb column (see 04_misc.sql).
type SavedSearch struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Query     json.RawMessage `json:"query"`
	CreatedAt time.Time       `json:"created_at"`
}

// ListSavedSearches returns the user's saved searches, ordered by name.
func (s *Store) ListSavedSearches(ctx context.Context, userID int64) ([]SavedSearch, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, query, created_at
		FROM timetable_gui.saved_search WHERE user_id = $1 ORDER BY name`, userID)
	if err != nil {
		return nil, fmt.Errorf("list saved searches: %w", err)
	}
	defer rows.Close()
	out := []SavedSearch{}
	for rows.Next() {
		var ss SavedSearch
		if err := rows.Scan(&ss.ID, &ss.Name, &ss.Query, &ss.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ss)
	}
	return out, rows.Err()
}

// CreateSavedSearch stores a named filter preset for the user.
func (s *Store) CreateSavedSearch(ctx context.Context, userID int64, name string, query json.RawMessage) (int64, error) {
	if len(query) == 0 {
		query = json.RawMessage("{}")
	}
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO timetable_gui.saved_search (user_id, name, query)
		VALUES ($1, $2, $3::jsonb) RETURNING id`, userID, name, string(query)).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create saved search: %w", err)
	}
	return id, nil
}

// DeleteSavedSearch removes a saved search the user owns; ok reports a match.
func (s *Store) DeleteSavedSearch(ctx context.Context, userID, id int64) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.saved_search WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
