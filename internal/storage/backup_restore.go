package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const pendingRestoreSuffix = ".restore-pending"

// StageRestore snapshots the selected file so its later modification or removal
// cannot change what the next application startup restores.
func (s *Store) StageRestore(ctx context.Context, path string) error {
	if err := s.checkBackupSource(path); err != nil {
		return err
	}
	source, err := openBackup(path)
	if err != nil {
		return err
	}
	defer source.Close()
	return exportBackup(ctx, source, s.path+pendingRestoreSuffix, func(copy string) error {
		_, err := InspectBackup(ctx, copy)
		return err
	})
}

// ApplyPendingRestore runs before the desktop starts other database work.
func (s *Store) ApplyPendingRestore(ctx context.Context) (string, error) {
	pending := s.path + pendingRestoreSuffix
	if _, err := os.Stat(pending); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	stamp := time.Now().UTC().Format("20060102-150405.000000000")
	claimed := s.path + ".restore-source-" + stamp + ".db"
	if err := os.Rename(pending, claimed); err != nil {
		return "", fmt.Errorf("claim pending restore: %w", err)
	}
	safety := filepath.Join(filepath.Dir(s.path), "ChessNexus-before-restore-"+stamp+".db")
	if err := s.ExportBackup(ctx, safety); err != nil {
		return "", fmt.Errorf("create safety backup before restoring: %w", err)
	}
	if err := s.restoreBackup(ctx, claimed); err != nil {
		return safety, err
	}
	_ = os.Remove(claimed)
	return safety, nil
}

// Keep the table order parent-first for inserts and child-first for deletes.
// Copy only known columns into the application's own schema.
var restoreTables = [...]struct{ name, columns string }{
	{"settings", "key,value"},
	{"games", "id,fingerprint,pgn,white,black,event,played_on,search_text,result,plies,time_class"},
	{"training_exercises", "id,game_id,ply,style,side,solution,evidence"},
	{"training_attempts", "id,exercise_id,move,correct,attempted_at,assisted"},
	{"training_reviews", "id,exercise_id,level,completed,reviewed_at,due_at,revealed"},
	{"review_metrics", "game_id,side,phase,moves,blunders,scored,quality"},
	{"game_reviews", "game_id,report"},
	{"review_checkpoints", "game_id,signature,ply,evidence"},
}

func (s *Store) restoreBackup(ctx context.Context, path string) error {
	if err := s.checkBackupSource(path); err != nil {
		return err
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA trusted_schema = OFF"); err != nil {
		return err
	}
	uri := databaseURI(path)
	uri.RawQuery = url.Values{"mode": {"ro"}}.Encode()
	if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS restore_source", uri.String()); err != nil {
		return err
	}
	defer func() {
		// Detach even after a timeout, before returning the connection to the pool.
		detachCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, err := conn.ExecContext(detachCtx, "DETACH DATABASE restore_source"); err != nil {
			// Drop the pooled connection if it still has an attachment.
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA restore_source.user_version").Scan(&version); err != nil {
		return err
	}
	if version != len(migrations) {
		return fmt.Errorf("full restoration requires schema %d; backup has schema %d", len(migrations), version)
	}
	if err := rejectRestoreForeignKeyErrors(ctx, tx); err != nil {
		return err
	}
	var floor int64
	if err := tx.QueryRowContext(ctx, `SELECT MAX(COALESCE((SELECT MAX(id) FROM games), 0),
		COALESCE((SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'deleted_game_id_floor'), 0))`).Scan(&floor); err != nil {
		return err
	}
	for i := len(restoreTables) - 1; i >= 0; i-- {
		if _, err := tx.ExecContext(ctx, "DELETE FROM main."+restoreTables[i].name); err != nil {
			return err
		}
	}
	for _, table := range restoreTables {
		if _, err := tx.ExecContext(ctx, "INSERT INTO main."+table.name+" ("+table.columns+") SELECT "+table.columns+" FROM restore_source."+table.name); err != nil {
			return fmt.Errorf("restore %s: %w", table.name, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES ('deleted_game_id_floor', ?)
		ON CONFLICT(key) DO UPDATE SET value = MAX(CAST(value AS INTEGER), CAST(excluded.value AS INTEGER))`, floor); err != nil {
		return err
	}
	return tx.Commit()
}

func rejectRestoreForeignKeyErrors(ctx context.Context, tx *sql.Tx) error {
	// The target constraints also validate inserts, including backups with missing constraints.
	var table string
	err := tx.QueryRowContext(ctx, `SELECT "table" FROM pragma_foreign_key_check(NULL, 'restore_source') LIMIT 1`).Scan(&table)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("the backup contains an orphaned record in %s", table)
}
