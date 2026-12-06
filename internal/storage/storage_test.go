package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOpenAndReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "personal space #1", "chess-nexus.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	status, err := store.Status(ctx)
	if err != nil || status != (Status{Path: path, SchemaVersion: len(migrations)}) {
		t.Fatalf("status = %+v, error = %v", status, err)
	}
	var foreignKeys int
	if err := store.db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, error = %v", foreignKeys, err)
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO settings (key, value) VALUES (?, ?)", "test", "persisted"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() == 0 {
		t.Fatalf("database file missing or empty: %v", err)
	}

	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var value string
	if err := reopened.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", "test").Scan(&value); err != nil || value != "persisted" {
		t.Fatalf("reopened value = %q, error = %v", value, err)
	}
}

func TestConcurrentInitialization(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "chess-nexus.db")
	const launchers = 5
	results := make(chan error, launchers)
	for range launchers {
		go func() {
			store, err := Open(ctx, path)
			if err == nil {
				err = store.Close()
			}
			results <- err
		}()
	}
	for range launchers {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
}

func TestRejectsNewerSchema(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "chess-nexus.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.db.ExecContext(ctx, "PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	other, err := Open(ctx, path)
	if other != nil {
		other.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "unsupported schema version 999") {
		t.Fatalf("unexpected error: %v", err)
	}
	status, err := store.Status(ctx)
	if err != nil || status.SchemaVersion != 999 {
		t.Fatalf("schema version = %d, error = %v", status.SchemaVersion, err)
	}
}

func TestOpenReportsBlockedDirectory(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "ChessNexus")
	if err := os.WriteFile(blocked, []byte("existing file"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(t.Context(), filepath.Join(blocked, "chess-nexus.db"))
	if store != nil {
		store.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "create database directory") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOpenDefaultOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows data directory")
	}
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	store, err := OpenDefault(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if want := filepath.Join(root, "ChessNexus", "chess-nexus.db"); store.path != want {
		t.Fatalf("database path = %q, want %q", store.path, want)
	}
}
