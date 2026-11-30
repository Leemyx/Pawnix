package main

import (
	"context"
	"time"

	"chessnexus/internal/storage"
)

func (app *App) ImportChessCom(username, contact string, limit int) (storage.ImportResult, error) {
	if app.storageErr != nil {
		return storage.ImportResult{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 90*time.Second)
	defer cancel()
	games, err := app.pubAPI.CompletedGames(ctx, username, contact, limit)
	if err != nil || len(games) == 0 {
		return storage.ImportResult{}, err
	}
	return app.store.SaveGames(ctx, games)
}
