package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWritePGNReplacesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "example.pgn")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	const pgn = "1. e4 e5 *"
	if err := writePGN(path, pgn); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != pgn {
		t.Fatalf("export = %q, error = %v", data, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary file was retained: %v, %v", files, err)
	}
}

func TestStorageStatusReportsInitializationError(t *testing.T) {
	want := errors.New("database directory is unavailable")
	app := App{storageErr: want}
	if _, err := app.StorageStatus(); !errors.Is(err, want) {
		t.Fatalf("StorageStatus error = %v, want %v", err, want)
	}
}
