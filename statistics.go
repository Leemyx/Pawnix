package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
)

func (app *App) PlayerStatistics(filter storage.StatisticsFilter) (storage.Statistics, error) {
	if app.storageErr != nil {
		return storage.Statistics{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 8*time.Second)
	defer cancel()
	return app.store.PlayerStatistics(ctx, filter)
}

func (app *App) LibraryCounts() (storage.LibraryCounts, error) {
	if app.storageErr != nil {
		return storage.LibraryCounts{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.GameCounts(ctx)
}

const ratingSetting = "chesscom.rating-snapshot"

func (app *App) SavedRatings(username string) (*pubapi.RatingSnapshot, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	value, err := app.store.Setting(ctx, ratingSetting)
	if err != nil || value == "" {
		return nil, err
	}
	var snapshot pubapi.RatingSnapshot
	if err := json.Unmarshal([]byte(value), &snapshot); err != nil {
		return nil, err
	}
	if !strings.EqualFold(snapshot.Username, strings.TrimSpace(username)) {
		return nil, nil
	}
	return &snapshot, nil
}

func (app *App) RefreshRatings(username, contact string) (pubapi.RatingSnapshot, error) {
	if app.storageErr != nil {
		return pubapi.RatingSnapshot{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 18*time.Second)
	defer cancel()
	snapshot, err := app.pubAPI.Ratings(ctx, username, contact)
	if err != nil {
		return snapshot, err
	}
	if len(snapshot.Ratings) == 0 {
		return snapshot, errors.New("Chess.com has no standard chess ratings for this player")
	}
	value, err := json.Marshal(snapshot)
	if err != nil {
		return snapshot, err
	}
	return snapshot, app.store.SaveSetting(ctx, ratingSetting, string(value))
}
