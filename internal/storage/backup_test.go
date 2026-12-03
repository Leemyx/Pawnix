package storage

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupPreservesCurrentDataAndExistingFiles(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	source := filepath.Join(dir, "live.db")
	destination := filepath.Join(dir, "copy ' with spaces.db")
	store, err := Open(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SaveSetting(ctx, "training", "original"); err != nil {
		t.Fatal(err)
	}
	game, err := store.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReviewCheckpoint(ctx, game.FirstID, "test", 0, "saved move"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveExercise(ctx, game.FirstID, 0, "Best", "w", "e2e4", "example"); err != nil {
		t.Fatal(err)
	}
	if err := store.ExportBackup(ctx, destination); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSetting(ctx, "training", "updated"); err != nil {
		t.Fatal(err)
	}
	for _, existing := range []string{source, destination} {
		if err := store.ExportBackup(ctx, existing); err == nil {
			t.Fatalf("backup overwrote %s", existing)
		}
	}
	canceled := filepath.Join(dir, "canceled.db")
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.ExportBackup(canceledCtx, canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled backup returned %v", err)
	}
	if _, err := os.Stat(canceled); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled backup left a destination file: %v", err)
	}
	before, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	want := BackupPreview{Path: destination, SchemaVersion: len(migrations), Games: 1, Exercises: 1}
	if got, err := InspectBackup(ctx, destination); err != nil || got != want {
		t.Fatalf("backup preview = %+v, %v; want %+v", got, err, want)
	}
	if after, err := os.ReadFile(destination); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("inspection modified the backup: %v", err)
	}
	backup, err := Open(ctx, destination)
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	if value, err := backup.Setting(ctx, "training"); err != nil || value != "original" {
		t.Fatalf("backup setting = %q, %v", value, err)
	}
	if value, err := store.Setting(ctx, "training"); err != nil || value != "updated" {
		t.Fatalf("source setting = %q, %v", value, err)
	}
	if count, err := backup.ReviewCheckpointCount(ctx, game.FirstID, "test"); err != nil || count != 1 {
		t.Fatalf("backup checkpoints = %d, %v", count, err)
	}
	var integrity string
	if err := backup.db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("backup integrity = %q, %v", integrity, err)
	}
}

func TestBackupInspectionRejectsInvalidFiles(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	invalid := filepath.Join(dir, "invalid.db")
	if err := os.WriteFile(invalid, []byte("not SQLite"), 0o600); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(dir, "foreign.db")
	db, err := sql.Open("sqlite", foreign)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA user_version = 9; CREATE TABLE settings (id INTEGER)"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{invalid, foreign, filepath.Join(dir, "missing.db")} {
		if _, err := InspectBackup(ctx, path); err == nil {
			t.Fatalf("inspection accepted %s", path)
		}
	}
}

func TestRecoverBackupGamesMergesWithoutOverwriting(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	open := func(name string) *Store {
		t.Helper()
		store, err := Open(ctx, filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.Close() })
		return store
	}
	current := open("current.db")
	source := open("source.db")
	retained := sampleGame()
	duplicate := retained
	duplicate.PGN += "\n{Different notes in the backup}"
	missing := retained
	missing.Event = "Recovered event"
	if _, err := source.SaveGames(ctx, []GameInput{duplicate, missing}); err != nil {
		t.Fatal(err)
	}
	game, err := current.SaveGames(ctx, []GameInput{retained})
	if err != nil {
		t.Fatal(err)
	}
	page, err := source.ListGames(ctx, missing.Event, "", 0)
	if err != nil || len(page.Games) != 1 {
		t.Fatalf("source game = %+v, %v", page, err)
	}
	const report = `{"moves":[{},{}]}`
	metrics := []ReviewMetrics{{Side: "w", Phase: "opening", Moves: 1}, {Side: "b", Phase: "opening", Moves: 1}}
	if err := source.SaveCompletedGameReview(ctx, page.Games[0].ID, metrics, report); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "backup.db")
	if err := source.ExportBackup(ctx, path); err != nil {
		t.Fatal(err)
	}
	if reviews, err := current.RecoverBackupReviews(ctx, path); err != nil || reviews != (RecoveredReviews{Missing: 1}) {
		t.Fatalf("missing game recovery = %+v, %v", reviews, err)
	}
	result, err := current.RecoverBackupGames(ctx, path)
	if err != nil || result.Added != 1 || result.Duplicates != 1 || result.FirstID == game.FirstID {
		t.Fatalf("recovery = %+v, %v", result, err)
	}
	if reviews, err := current.RecoverBackupReviews(ctx, path); err != nil || reviews != (RecoveredReviews{Added: 1}) {
		t.Fatalf("review recovery = %+v, %v", reviews, err)
	}
	if got, err := current.CompletedGameReview(ctx, result.FirstID); err != nil || got != report {
		t.Fatalf("recovered review = %q, %v", got, err)
	}
	if reviews, err := current.RecoverBackupReviews(ctx, path); err != nil || reviews != (RecoveredReviews{Kept: 1}) {
		t.Fatalf("repeated review recovery = %+v, %v", reviews, err)
	}
	if pgn, err := current.GamePGN(ctx, game.FirstID); err != nil || pgn != retained.PGN {
		t.Fatalf("existing game changed: %q, %v", pgn, err)
	}
	if again, err := current.RecoverBackupGames(ctx, path); err != nil || again.Added != 0 || again.Duplicates != 2 {
		t.Fatalf("repeat recovery = %+v, %v", again, err)
	}
	if _, err := current.RecoverBackupGames(ctx, current.path); err == nil {
		t.Fatal("recovery accepted the active database")
	}
	other := open("other.db")
	if _, err := source.db.ExecContext(ctx, "UPDATE games SET fingerprint = '' WHERE event = ?", missing.Event); err != nil {
		t.Fatal(err)
	}
	if _, err := other.RecoverBackupGames(ctx, source.path); err == nil {
		t.Fatal("recovery accepted a damaged game record")
	}
	if page, err := other.ListGames(ctx, "", "", 0); err != nil || len(page.Games) != 0 {
		t.Fatalf("failed recovery left games behind: %+v, %v", page, err)
	}
}
