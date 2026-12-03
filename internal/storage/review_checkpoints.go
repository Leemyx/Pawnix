package storage

import (
	"context"
	"errors"
)

func (s *Store) ReviewCheckpointCount(ctx context.Context, gameID int64, signature string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM review_checkpoints
 WHERE game_id = ? AND signature = ?`, gameID, signature).Scan(&count)
	return count, err
}

func (s *Store) ReviewCheckpoints(ctx context.Context, gameID int64, signature string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT ply, evidence FROM review_checkpoints
 WHERE game_id = ? AND signature = ? ORDER BY ply`, gameID, signature)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var checkpoints []string
	for rows.Next() {
		var ply int
		var evidence string
		if err := rows.Scan(&ply, &evidence); err != nil {
			return nil, err
		}
		if ply != len(checkpoints) {
			return nil, errors.New("saved review is missing a move")
		}
		checkpoints = append(checkpoints, evidence)
	}
	return checkpoints, rows.Err()
}

func (s *Store) SaveReviewCheckpoint(ctx context.Context, gameID int64, signature string, ply int, evidence string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO review_checkpoints VALUES (?, ?, ?, ?)
 ON CONFLICT(game_id, signature, ply) DO UPDATE SET evidence = excluded.evidence`, gameID, signature, ply, evidence)
	return err
}
