package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"chessnexus/internal/intelligence"
	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

func (app *App) GenerateTrainingExercise(id string, gameID int64, side, style string) (*intelligence.TrainingExercise, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, done, err := app.beginStudyTask(id)
	if err != nil {
		return nil, err
	}
	defer done()
	pgn, err := app.store.GamePGN(ctx, gameID)
	if err != nil {
		return nil, err
	}
	skip, err := app.store.TrainingPlies(ctx, gameID, side, style)
	if err != nil {
		return nil, err
	}
	detector, err := app.studyDetector()
	if err != nil {
		return nil, err
	}
	exercise, err := detector.ExerciseFromGame(ctx, pgn, side, intelligence.Style(style), skip)
	if err != nil || exercise == nil {
		return exercise, err
	}
	data, err := json.Marshal(exercise)
	if err != nil {
		return nil, err
	}
	exercise.ID, err = app.store.SaveExercise(ctx, gameID, exercise.Ply, style, side, exercise.Solution, string(data))
	return exercise, err
}

func (app *App) SubmitTrainingMove(id int64, move string) (bool, error) {
	if app.storageErr != nil {
		return false, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	evidence, err := app.store.ExerciseEvidence(ctx, id)
	if err != nil {
		return false, err
	}
	var exercise intelligence.TrainingExercise
	if err := json.Unmarshal([]byte(evidence), &exercise); err != nil {
		return false, err
	}
	setup, err := chess.FEN(exercise.FEN)
	if err != nil {
		return false, err
	}
	pos := chess.NewGame(setup).Position()
	notation := chess.UCINotation{}
	for candidate := range pos.ValidMovesIter {
		if notation.Encode(pos, &candidate) == move {
			return app.store.RecordTrainingAttempt(ctx, id, move)
		}
	}
	return false, errors.New("the submitted move is illegal")
}

func (app *App) TrainingStats() (storage.TrainingStats, error) {
	if app.storageErr != nil {
		return storage.TrainingStats{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.TrainingStats(ctx)
}
