package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
)

func (s *Store) RecoverBackupGames(ctx context.Context, path string) (ImportResult, error) {
	read, closeBackup, err := s.beginBackupRecovery(ctx, path)
	if err != nil {
		return ImportResult{}, err
	}
	defer closeBackup()
	rows, err := read.QueryContext(ctx, `SELECT fingerprint,pgn,white,black,event,played_on,search_text,result,plies,time_class FROM games ORDER BY id`)
	if err != nil {
		return ImportResult{}, err
	}
	defer rows.Close()
	write, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ImportResult{}, err
	}
	defer write.Rollback()
	insert, err := write.PrepareContext(ctx, insertGame+" RETURNING id")
	if err != nil {
		return ImportResult{}, err
	}
	defer insert.Close()
	var result ImportResult
	for rows.Next() {
		var key, pgn, white, black, event, playedOn, searchText, outcome, timeClass string
		var plies int
		if err := rows.Scan(&key, &pgn, &white, &black, &event, &playedOn, &searchText, &outcome, &plies, &timeClass); err != nil {
			return ImportResult{}, err
		}
		if len(key) != 2*sha256.Size || len(pgn) > MaxPGNBytes || strings.TrimSpace(pgn) == "" {
			return ImportResult{}, errors.New("the backup contains an invalid game record")
		}
		var id int64
		err := insert.QueryRowContext(ctx, key, pgn, white, black, event, playedOn, searchText, outcome, plies, timeClass).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			result.Duplicates++
			continue
		}
		if err != nil {
			return ImportResult{}, fmt.Errorf("recover game: %w", err)
		}
		if result.FirstID == 0 {
			result.FirstID = id
		}
		result.Added++
	}
	if err := rows.Err(); err != nil {
		return ImportResult{}, err
	}
	if err := read.Commit(); err != nil {
		return ImportResult{}, err
	}
	return result, write.Commit()
}

func (s *Store) beginBackupRecovery(ctx context.Context, path string) (*sql.Tx, func(), error) {
	if err := s.checkBackupSource(path); err != nil {
		return nil, nil, err
	}
	backup, err := openBackup(path)
	if err != nil {
		return nil, nil, err
	}
	read, err := backup.BeginTx(ctx, nil)
	if err != nil {
		backup.Close()
		return nil, nil, err
	}
	closeBackup := func() {
		read.Rollback()
		backup.Close()
	}
	if _, err := inspectBackup(ctx, read, path); err != nil {
		closeBackup()
		return nil, nil, err
	}
	return read, closeBackup, nil
}

func (s *Store) checkBackupSource(path string) error {
	currentInfo, err := os.Stat(s.path)
	if err != nil {
		return err
	}
	backupInfo, err := os.Stat(path)
	if err != nil {
		return err
	}
	if os.SameFile(currentInfo, backupInfo) {
		return errors.New("choose a backup file separate from the open library")
	}
	return nil
}
