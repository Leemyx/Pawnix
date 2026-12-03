package main

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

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
