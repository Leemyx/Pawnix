package storage

import "context"

func (s *Store) MoveClassification(ctx context.Context, key string) (string, error) {
	var evidence string
	err := s.db.QueryRowContext(ctx, "SELECT evidence FROM move_classification_cache WHERE cache_key = ?", key).Scan(&evidence)
	return evidence, err
}

func (s *Store) SaveMoveClassification(ctx context.Context, key, evidence string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `
  INSERT INTO move_classification_cache(cache_key,evidence) VALUES (?,?)
  ON CONFLICT(cache_key) DO UPDATE SET evidence=excluded.evidence,stored_at=unixepoch()`, key, evidence); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `
  DELETE FROM move_classification_cache WHERE cache_key IN (
   SELECT cache_key FROM move_classification_cache ORDER BY stored_at DESC, rowid DESC LIMIT -1 OFFSET 8192
  )`); err != nil {
		return err
	}
	return tx.Commit()
}
