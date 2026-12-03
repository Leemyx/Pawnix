package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type RecoveredReviews struct {
	Added   int `json:"added"`
	Kept    int `json:"kept"`
	Missing int `json:"missing"`
}

func (s *Store) RecoverBackupReviews(ctx context.Context, path string) (RecoveredReviews, error) {
	read, closeBackup, err := s.beginBackupRecovery(ctx, path)
	if err != nil {
		return RecoveredReviews{}, err
	}
	defer closeBackup()
	rows, err := read.QueryContext(ctx, `SELECT g.id, g.fingerprint, g.plies, r.report
 FROM game_reviews r JOIN games g ON g.id = r.game_id ORDER BY g.id`)
	if err != nil {
		return RecoveredReviews{}, err
	}
	defer rows.Close()
	write, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RecoveredReviews{}, err
	}
	defer write.Rollback()
	var result RecoveredReviews
	for rows.Next() {
		var sourceID, gameID int64
		var plies int
		var key, report string
		var exists bool
		if err := rows.Scan(&sourceID, &key, &plies, &report); err != nil {
			return RecoveredReviews{}, err
		}
		err := write.QueryRowContext(ctx, `SELECT g.id, EXISTS(SELECT 1 FROM game_reviews r WHERE r.game_id = g.id)
 OR EXISTS(SELECT 1 FROM review_metrics m WHERE m.game_id = g.id) FROM games g WHERE g.fingerprint = ?`, key).Scan(&gameID, &exists)
		if errors.Is(err, sql.ErrNoRows) {
			result.Missing++
			continue
		}
		if err != nil {
			return RecoveredReviews{}, err
		}
		if exists {
			result.Kept++
			continue
		}
		var header struct{ Moves []json.RawMessage }
		if err := json.Unmarshal([]byte(report), &header); err != nil || plies == 0 || len(header.Moves) != plies {
			return RecoveredReviews{}, errors.New("the backup contains an invalid game review")
		}
		if err := copyReviewMetrics(ctx, read, write, sourceID, gameID, plies); err != nil {
			return RecoveredReviews{}, err
		}
		if _, err := write.ExecContext(ctx, "INSERT INTO game_reviews VALUES (?, ?)", gameID, report); err != nil {
			return RecoveredReviews{}, err
		}
		result.Added++
	}
	if err := rows.Err(); err != nil {
		return RecoveredReviews{}, err
	}
	if err := read.Commit(); err != nil {
		return RecoveredReviews{}, err
	}
	return result, write.Commit()
}

func copyReviewMetrics(ctx context.Context, read, write *sql.Tx, sourceID, gameID int64, plies int) error {
	rows, err := read.QueryContext(ctx, "SELECT side, phase, moves, blunders, scored, quality FROM review_metrics WHERE game_id = ?", sourceID)
	if err != nil {
		return err
	}
	defer rows.Close()
	var reviewed int
	for rows.Next() {
		var row ReviewMetrics
		if err := rows.Scan(&row.Side, &row.Phase, &row.Moves, &row.Blunders, &row.Scored, &row.Quality); err != nil {
			return err
		}
		if _, err := write.ExecContext(ctx, insertReviewMetrics, gameID, row.Side, row.Phase, row.Moves, row.Blunders, row.Scored, row.Quality); err != nil {
			return fmt.Errorf("recover review statistics: %w", err)
		}
		reviewed += row.Moves
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if reviewed != plies {
		return errors.New("the backup contains incomplete review statistics")
	}
	return nil
}
