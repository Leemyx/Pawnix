package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"chessnexus/internal/storage"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (app *App) SaveGames(games []storage.GameInput) (storage.ImportResult, error) {
	if app.storageErr != nil {
		return storage.ImportResult{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 10*time.Second)
	defer cancel()
	return app.store.SaveGames(ctx, games)
}

func (app *App) ListGames(search, result string, offset int) (storage.GamePage, error) {
	if app.storageErr != nil {
		return storage.GamePage{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.ListGames(ctx, search, result, offset)
}

func (app *App) DeleteGames(ids []int64) (int, error) {
	if app.storageErr != nil {
		return 0, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 10*time.Second)
	defer cancel()
	return app.store.DeleteGames(ctx, ids)
}

func (app *App) GamePGN(id int64) (string, error) {
	if app.storageErr != nil {
		return "", app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.GamePGN(ctx, id)
}

func (app *App) ExportPGN(pgn string) (bool, error) {
	if strings.TrimSpace(pgn) == "" || len(pgn) > storage.MaxPGNBytes {
		return false, errors.New("PGN export must be between 1 byte and 4 MiB")
	}
	path, err := runtime.SaveFileDialog(app.ctx, runtime.SaveDialogOptions{
		Title:           "Export chess game",
		DefaultFilename: "chess-nexus.pgn",
		Filters:         []runtime.FileFilter{{DisplayName: "Portable Game Notation", Pattern: "*.pgn"}},
	})
	if err != nil || path == "" {
		return false, err
	}
	if err := writePGN(path, pgn); err != nil {
		return false, err
	}
	return true, nil
}

func writePGN(path, pgn string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".chess-nexus-*.pgn")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(pgn)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (app *App) FilterGames(search, result string, offset int, filters storage.GameFilters) (storage.GamePage, error) {
	if app.storageErr != nil {
		return storage.GamePage{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.FilterGames(ctx, search, result, offset, filters)
}
