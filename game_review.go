package main

import (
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
	detector, err := app.studyDetector()
	if err != nil {
		return intelligence.GameReview{}, err
	}
	result, err := detector.ReviewGame(ctx, pgn, func(done, total int) {
		runtime.EventsEmit(app.ctx, "chess:game-review:"+id, GameReviewProgress{Done: done, Total: total})
	})
	if err != nil {
		return result, err
	}
	return result, app.store.SaveReviewMetrics(ctx, gameID, result.Metrics)
}
