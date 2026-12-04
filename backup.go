package main

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"chessnexus/internal/storage"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (app *App) StageDatabaseRestore(path string) error {
	if app.storageErr != nil {
		return app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 2*time.Minute)
	defer cancel()
	return app.store.StageRestore(ctx, path)
}

func (app *App) PreviewDatabaseBackup() (*storage.BackupPreview, error) {
	path, err := runtime.OpenFileDialog(app.ctx, runtime.OpenDialogOptions{
		Title:   "Inspect Chess Nexus backup",
		Filters: []runtime.FileFilter{{DisplayName: "SQLite database", Pattern: "*.db"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	preview, err := storage.InspectBackup(app.ctx, path)
	if err != nil {
		return nil, err
	}
	return &preview, nil
}

func (app *App) RecoverBackupGames(path string) (storage.ImportResult, error) {
	if app.storageErr != nil {
		return storage.ImportResult{}, app.storageErr
	}
	return app.store.RecoverBackupGames(app.ctx, path)
}

func (app *App) RecoverBackupReviews(path string) (storage.RecoveredReviews, error) {
	if app.storageErr != nil {
		return storage.RecoveredReviews{}, app.storageErr
	}
	return app.store.RecoverBackupReviews(app.ctx, path)
}

func (app *App) ExportDatabaseBackup() (string, error) {
	if app.storageErr != nil {
		return "", app.storageErr
	}
	path, err := runtime.SaveFileDialog(app.ctx, runtime.SaveDialogOptions{
		Title:           "Save Chess Nexus backup",
		DefaultFilename: "ChessNexus-backup-" + time.Now().Format("2006-01-02-150405") + ".db",
		Filters:         []runtime.FileFilter{{DisplayName: "SQLite database", Pattern: "*.db"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), ".db") {
		path += ".db"
	}
	if err := app.store.ExportBackup(app.ctx, path); err != nil {
		return "", err
	}
	return path, nil
}
