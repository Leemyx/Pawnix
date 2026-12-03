package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"chessnexus/internal/intelligence"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type GameReviewProgress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

func (app *App) ReviewSavedGame(id string, gameID int64) (intelligence.GameReview, error) {
	if app.storageErr != nil {
		return intelligence.GameReview{}, app.storageErr
	}
	ctx, done, err := app.startStudyTask(id, 45*time.Minute, true)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	defer done()
	pgn, err := app.store.GamePGN(ctx, gameID)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	status := app.engine.Status()
	options := app.studyOptions(status.Config)
	detector, err := intelligence.NewDetector(app.engine, options)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	result, err := detector.ReviewGame(ctx, pgn, func(done, total int) {
		runtime.EventsEmit(app.ctx, "chess:game-review:"+id, GameReviewProgress{Done: done, Total: total})
	})
	if err != nil {
		return result, err
	}
	verified := app.engine.Status()
	if verified.Revision != status.Revision {
		return intelligence.GameReview{}, errors.New("Stockfish settings changed during the review. Run the analysis again.")
	}
	result.Source = &intelligence.GameReviewSource{
		Engine: verified.Name, Config: status.Config, Options: options, SavedAt: time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.Marshal(result)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	return result, app.store.SaveCompletedGameReview(ctx, gameID, result.Metrics, string(data))
}

func (app *App) LoadSavedGameReview(gameID int64) (*intelligence.GameReview, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	report, err := app.store.CompletedGameReview(ctx, gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result intelligence.GameReview
	if err := json.Unmarshal([]byte(report), &result); err != nil {
		return nil, err
	}
	return &result, nil
}
