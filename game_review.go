package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type GameReviewProgress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// Limit search work for the optional fast report only. Keep the configured
// thread/hash limits, grading model and tactical verification rules.
func (app *App) gameReviewOptions(config engine.Config, fast bool) intelligence.Options {
	options := app.studyOptions(config)
	if fast {
		options.CandidateLines = 2
		options.VerifyDepth = min(options.VerifyDepth, 14)
		options.ProbeDepth = min(options.ProbeDepth, options.VerifyDepth-1, 12)
		options.ProbeMS = min(options.ProbeMS, 250)
		options.VerifyMS = min(options.VerifyMS, 750)
	}
	return options
}

func (app *App) SavedGameReviewProgress(gameID int64, fast bool) (int, error) {
	if app.storageErr != nil {
		return 0, app.storageErr
	}
	status := app.engine.Status()
	if status.Kind != "ready" {
		return 0, nil
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	pgn, err := app.store.GamePGN(ctx, gameID)
	if err != nil {
		return 0, err
	}
	signature, err := reviewSignature(pgn, status, app.gameReviewOptions(status.Config, fast))
	if err != nil {
		return 0, err
	}
	return app.store.ReviewCheckpointCount(ctx, gameID, signature)
}

func (app *App) ReviewSavedGame(id string, gameID int64, fast bool) (intelligence.GameReview, error) {
	return app.reviewSavedGame(id, gameID, fast, func(done, total int) {
		runtime.EventsEmit(app.ctx, "chess:game-review:"+id, GameReviewProgress{Done: done, Total: total})
	})
}

func (app *App) reviewSavedGame(id string, gameID int64, fast bool, progress func(int, int)) (intelligence.GameReview, error) {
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
	options := app.gameReviewOptions(status.Config, fast)
	signature, err := reviewSignature(pgn, status, options)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	checkpoints, err := app.store.ReviewCheckpoints(ctx, gameID, signature)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	saved := make([]intelligence.Review, len(checkpoints))
	for i, data := range checkpoints {
		if err := json.Unmarshal([]byte(data), &saved[i]); err != nil {
			return intelligence.GameReview{}, fmt.Errorf("loading saved half-move %d: %w", i+1, err)
		}
	}
	detector, err := intelligence.NewDetector(app.engine, options)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	checkRevision := func() error {
		if app.engine.Status().Revision != status.Revision {
			return errors.New("Stockfish settings changed during the review. Start the analysis again.")
		}
		return nil
	}
	result, err := detector.ResumeGameReview(ctx, pgn, saved, func(ply int, review intelligence.Review) error {
		if err := checkRevision(); err != nil {
			return err
		}
		data, err := json.Marshal(review)
		if err != nil {
			return err
		}
		return app.store.SaveReviewCheckpoint(ctx, gameID, signature, ply, string(data))
	}, progress)
	if err != nil {
		return result, err
	}
	if err := checkRevision(); err != nil {
		return intelligence.GameReview{}, err
	}
	result.Source = &intelligence.GameReviewSource{
		Fast: fast, Engine: status.Name, Config: status.Config, Options: options, SavedAt: time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.Marshal(result)
	if err != nil {
		return intelligence.GameReview{}, err
	}
	return result, app.store.SaveCompletedGameReview(ctx, gameID, result.Metrics, string(data))
}

func reviewSignature(pgn string, status engine.Status, options intelligence.Options) (string, error) {
	if status.Kind != "ready" {
		return "", errors.New("Stockfish must be ready to analyze the game")
	}
	file, err := os.Stat(status.Path)
	if err != nil {
		return "", fmt.Errorf("checking the Stockfish executable: %w", err)
	}
	// Advance Version when changes to the verifier make saved evidence incompatible.
	data, err := json.Marshal(struct {
		Version string
		PGN     [32]byte
		Engine  string
		Path    string
		Size    int64
		MTime   int64
		Config  engine.Config
		Options intelligence.Options
	}{Version: intelligence.ClassificationVersion, PGN: sha256.Sum256([]byte(pgn)), Engine: status.Name, Path: status.Path,
		Size: file.Size(), MTime: file.ModTime().UnixNano(), Config: status.Config, Options: options})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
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
	for _, move := range result.Moves {
		if move.AlgorithmVersion != intelligence.ClassificationVersion {
			return nil, nil
		}
	}
	return &result, nil
}
