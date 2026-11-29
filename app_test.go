package main

import (
	"errors"
	"testing"
)

func TestStorageStatusReportsInitializationError(t *testing.T) {
	want := errors.New("database directory is unavailable")
	app := App{storageErr: want}
	if _, err := app.StorageStatus(); !errors.Is(err, want) {
		t.Fatalf("StorageStatus error = %v, want %v", err, want)
	}
}
