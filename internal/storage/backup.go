package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func (s *Store) ExportBackup(ctx context.Context, destination string) error {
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
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", file.Name()); err != nil {
		return fmt.Errorf("create SQLite backup: %w", err)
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
