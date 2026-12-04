package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

type BackupPreview struct {
	Path          string `json:"path"`
	SchemaVersion int    `json:"schemaVersion"`
	Games         int    `json:"games"`
	Reviews       int    `json:"reviews"`
	Exercises     int    `json:"exercises"`
}

func InspectBackup(ctx context.Context, path string) (BackupPreview, error) {
	db, err := openBackup(path)
	if err != nil {
		return BackupPreview{}, err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return BackupPreview{}, fmt.Errorf("open backup for inspection: %w", err)
	}
	defer tx.Rollback()
	preview, err := inspectBackup(ctx, tx, path)
	if err != nil {
		return BackupPreview{}, err
	}
	return preview, tx.Commit()
}

func openBackup(path string) (*sql.DB, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("choose an absolute path to the backup")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, errors.New("choose a SQLite backup file with data")
	}
	uri := databaseURI(path)
	uri.RawQuery = url.Values{"mode": {"ro"}, "_pragma": {"trusted_schema(0)"}}.Encode()
	return sql.Open("sqlite", uri.String())
}

func inspectBackup(ctx context.Context, tx *sql.Tx, path string) (BackupPreview, error) {
	preview := BackupPreview{Path: path}
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&preview.SchemaVersion); err != nil {
		return BackupPreview{}, fmt.Errorf("read backup version: %w", err)
	}
	if preview.SchemaVersion < 9 || preview.SchemaVersion > len(migrations) {
		return BackupPreview{}, fmt.Errorf("backup schema %d is outside the supported range (9–%d)", preview.SchemaVersion, len(migrations))
	}
	var tables int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name IN
 ('settings','games','training_exercises','training_attempts','training_reviews','review_metrics','game_reviews','review_checkpoints')`).Scan(&tables); err != nil {
		return BackupPreview{}, err
	}
	if tables != 8 {
		return BackupPreview{}, errors.New("this file is missing Chess Nexus database tables")
	}
	var integrity string
	if err := tx.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&integrity); err != nil {
		return BackupPreview{}, fmt.Errorf("check backup integrity: %w", err)
	}
	if integrity != "ok" {
		return BackupPreview{}, errors.New("the backup failed SQLite's integrity check")
	}
	err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM games),
 (SELECT count(*) FROM game_reviews), (SELECT count(*) FROM training_exercises)`).Scan(&preview.Games, &preview.Reviews, &preview.Exercises)
	if err != nil {
		return BackupPreview{}, err
	}
	return preview, nil
}

func (s *Store) ExportBackup(ctx context.Context, destination string) error {
	return exportBackup(ctx, s.db, destination, nil)
}

func exportBackup(ctx context.Context, db *sql.DB, destination string, validate func(string) error) error {
	if !filepath.IsAbs(destination) {
		return errors.New("choose an absolute path for the backup")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	exists := errors.New("a file already exists at that location. Choose a new backup filename")
	if _, err := os.Lstat(destination); err == nil {
		return exists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check backup destination: %w", err)
	}
	// Write the SQLite snapshot beside the destination so publishing it needs no copy.
	file, err := os.CreateTemp(filepath.Dir(destination), ".chess-nexus-backup-*.tmp")
	if err != nil {
		return fmt.Errorf("prepare backup: %w", err)
	}
	defer os.Remove(file.Name())
	if err := file.Close(); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", file.Name()); err != nil {
		return fmt.Errorf("create SQLite backup: %w", err)
	}
	if validate != nil {
		if err := validate(file.Name()); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	reserved, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return exists
	}
	if err != nil {
		return fmt.Errorf("reserve backup destination: %w", err)
	}
	if err := reserved.Close(); err != nil {
		return errors.Join(err, os.Remove(destination))
	}
	if err := os.Rename(file.Name(), destination); err != nil {
		return errors.Join(fmt.Errorf("publish backup: %w", err), os.Remove(destination))
	}
	return nil
}
