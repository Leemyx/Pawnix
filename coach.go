package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"chessnexus/internal/coach"
	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
)

const coachSetting = "lm-studio-coach"

func (app *App) CoachConfig() (coach.Config, error) {
	defaults := coach.Config{Endpoint: coach.DefaultEndpoint, Level: "Beginner"}
	if app.storageErr != nil {
		return defaults, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	value, err := app.store.Setting(ctx, coachSetting)
	if err != nil || value == "" {
		return defaults, err
	}
	err = json.Unmarshal([]byte(value), &defaults)
	return defaults, err
}

func (app *App) SaveCoachConfig(config coach.Config) (coach.Config, error) {
	config, err := coach.Validate(config)
	if err != nil {
		return coach.Config{}, err
	}
	return config, app.saveEngineSetting(coachSetting, config)
}

func (app *App) CoachModels(config coach.Config) ([]string, error) {
	ctx, cancel := context.WithTimeout(app.ctx, 5*time.Second)
	defer cancel()
	return coach.Models(ctx, config)
}

func (app *App) ExplainVerifiedMove(id, fen, uci string) (coach.Explanation, error) {
	app.verifyMu.Lock()
	saved := app.lastCompare
	app.verifyMu.Unlock()
	var move intelligence.VerifiedMove
	if saved != nil && saved.fen == fen {
		for _, candidate := range saved.moves {
			if candidate.UCI == uci {
				move = candidate
				break
			}
		}
	}
	if !move.Verified || len(move.PV) == 0 {
		return coach.Explanation{}, errors.New("a completed Stockfish comparison is required")
	}
	ctx, done, err := app.beginStudyTask(id)
	if err != nil {
		return coach.Explanation{}, err
	}
	defer done()
	config, err := app.CoachConfig()
	if err != nil {
		config = coach.Config{}
	}
	facts := []string{
		fmt.Sprintf("Stockfish evaluated %s at depth %d.", move.SAN, move.Depth),
		"Verified continuation: " + strings.Join(move.PV, " "),
	}
	if move.LossCP != nil {
		facts = append(facts, fmt.Sprintf("Evaluation loss against the best candidate: %d centipawns.", *move.LossCP))
	}
	switch move.Score.Kind {
	case "cp":
		facts = append(facts, fmt.Sprintf("Stockfish score from White's side: %+.2f pawns.", float64(move.Score.Value)/100))
	case "mate":
		facts = append(facts, fmt.Sprintf("Stockfish mate score from White's side: %+d.", move.Score.Value))
	}
	facts = append(facts, move.Evidence...)
	if config.Model != "" {
		for _, manager := range []*engine.Manager{app.lc0, app.maia} {
			if manager != nil {
				if err := manager.ReleaseGPU(ctx); err != nil {
					return coach.Explanation{}, err
				}
			}
		}
	}
	return coach.Explain(ctx, config, fen, saved.style, facts), nil
}
