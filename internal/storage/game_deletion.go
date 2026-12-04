package storage

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// DeleteGames removes exactly the selected games and their dependent records.
func (s *Store) DeleteGames(ctx context.Context, ids []int64) (int, error) {
	if len(ids) == 0 || len(ids) > gamePageSize {
		return 0, fmt.Errorf("select between 1 and %d games", gamePageSize)
	}
	args := make([]any, len(ids))
	seen := make(map[int64]bool, len(ids))
	for i, id := range ids {
		if id <= 0 || seen[id] {
			return 0, errors.New("invalid game selection")
		}
		seen[id] = true
		args[i] = id
	}
	selected := "(" + strings.Repeat("?,", len(ids)-1) + "?)"
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	exercises := "(SELECT id FROM training_exercises WHERE game_id IN " + selected + ")"
	for _, query := range []string{
		"DELETE FROM training_attempts WHERE exercise_id IN " + exercises,
		"DELETE FROM training_reviews WHERE exercise_id IN " + exercises,
		"DELETE FROM training_exercises WHERE game_id IN " + selected,
		"DELETE FROM review_metrics WHERE game_id IN " + selected,
		"DELETE FROM game_reviews WHERE game_id IN " + selected,
		"DELETE FROM review_checkpoints WHERE game_id IN " + selected,
	} {
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return 0, fmt.Errorf("delete game dependents: %w", err)
		}
	}
	deleted, err := tx.ExecContext(ctx, "DELETE FROM games WHERE id IN "+selected, args...)
	if err != nil {
		return 0, err
	}
	count, err := deleted.RowsAffected()
	if err != nil {
		return 0, err
	}
	if count != int64(len(ids)) {
		return 0, errors.New("the selection contains a game that no longer exists")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES ('deleted_game_id_floor', ?)
		ON CONFLICT(key) DO UPDATE SET value = MAX(CAST(value AS INTEGER), CAST(excluded.value AS INTEGER))`, slices.Max(ids)); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?
		AND EXISTS (SELECT 1 FROM json_each(CASE WHEN json_valid(settings.value) THEN settings.value ELSE '{}' END, '$.Games') AS source
		            WHERE json_extract(source.value, '$.game.id') IN `+selected+`)`, append([]any{PlayerProfileSetting}, args...)...); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(count), nil
}
