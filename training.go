package main

import (
	"context"
	"database/sql"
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
	plan, err := app.store.GetTrainingPlan(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	minLossCP := 100
	for _, skill := range plan.Skills {
		if skill.Style == style {
			minLossCP = skill.ExerciseLossThreshold()
			break
		}
	}
	exercise, err := detector.ExerciseFromGame(ctx, pgn, side, intelligence.Style(style), skip, minLossCP)
	if err != nil || exercise == nil {
		return exercise, err
	}
	return app.saveTrainingExercise(ctx, gameID, side, exercise)
}

func (app *App) SaveGameMistakeExercise(id string, gameID int64, ply int) (*intelligence.TrainingExercise, error) {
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
	detector, err := app.studyDetector()
	if err != nil {
		return nil, err
	}
	exercise, side, err := detector.ExerciseAtPly(ctx, pgn, ply)
	if err != nil {
		return nil, err
	}
	return app.saveTrainingExercise(ctx, gameID, side, exercise)
}

func (app *App) saveTrainingExercise(ctx context.Context, gameID int64, side string, exercise *intelligence.TrainingExercise) (*intelligence.TrainingExercise, error) {
	data, err := json.Marshal(exercise)
	if err != nil {
		return nil, err
	}
	exercise.ID, err = app.store.SaveExercise(ctx, gameID, exercise.Ply, string(exercise.Style), side, exercise.Solution, string(data))
	if err != nil {
		return nil, err
	}
	return app.loadTrainingExercise(ctx, exercise.ID)
}

func (app *App) loadTrainingExercise(ctx context.Context, id int64) (*intelligence.TrainingExercise, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	evidence, err := app.store.ExerciseEvidence(ctx, id)
	if err != nil {
		return nil, err
	}
	return decodeTrainingExercise(id, evidence)
}

func decodeTrainingExercise(id int64, evidence string) (*intelligence.TrainingExercise, error) {
	exercise := new(intelligence.TrainingExercise)
	if err := json.Unmarshal([]byte(evidence), exercise); err != nil {
		return nil, err
	}
	exercise.ID = id
	return exercise, nil
}

// LoadTrainingExercise reopens a saved position without advancing its schedule.
func (app *App) LoadTrainingExercise(id int64) (*intelligence.TrainingExercise, error) {
	if id <= 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	exercise, err := app.loadTrainingExercise(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return exercise, err
}

func (app *App) NextTrainingReview(style string) (*intelligence.TrainingExercise, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	id, evidence, err := app.store.DueTrainingExercise(ctx, style, time.Now())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeTrainingExercise(id, evidence)
}

func (app *App) TrainingPlan() (storage.TrainingPlan, error) {
	if app.storageErr != nil {
		return storage.TrainingPlan{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.GetTrainingPlan(ctx, time.Now())
}

func (app *App) SubmitTrainingMove(task string, id int64, move string, assisted bool) (bool, error) {
	ctx, done, err := app.beginStudyTask(task)
	if err != nil {
		return false, err
	}
	defer done()
	exercise, err := app.loadTrainingExercise(ctx, id)
	if err != nil {
		return false, err
	}
	if move == "" {
		return false, app.store.SaveTrainingResult(ctx, id, "", false, true, time.Now())
	}
	setup, err := chess.FEN(exercise.FEN)
	if err != nil {
		return false, err
	}
	pos := chess.NewGame(setup).Position()
	notation := chess.UCINotation{}
	for candidate := range pos.ValidMovesIter {
		if notation.Encode(pos, &candidate) == move {
			correct := move == exercise.Solution
			if !correct {
				detector, err := app.studyDetector()
				if err != nil {
					return false, err
				}
				correct, err = detector.VerifyTrainingAlternative(ctx, pos, move, exercise.Solution)
				if err != nil {
					return false, err
				}
			}
			return correct, app.store.SaveTrainingResult(ctx, id, move, correct, assisted, time.Now())
		}
	}
	return false, errors.New("the submitted move is illegal")
}

func (app *App) ReplayTrainingReply(task string, id int64, moves []string) (string, error) {
	ctx, done, err := app.beginStudyTask(task)
	if err != nil {
		return "", err
	}
	defer done()
	exercise, err := app.loadTrainingExercise(ctx, id)
	if err != nil {
		return "", err
	}
	if len(moves) == 0 || len(moves)%2 == 0 || len(moves) > 499 {
		return "", errors.New("provide a legal replay ending with your move")
	}
	setup, err := chess.FEN(exercise.FEN)
	if err != nil {
		return "", err
	}
	game := chess.NewGame(setup)
	for _, move := range moves {
		if game.Outcome() != chess.NoOutcome {
			return "", errors.New("the replay has already ended")
		}
		if err := game.PushNotationMove(move, chess.UCINotation{}, &chess.PushMoveOptions{ForceMainline: true}); err != nil {
			return "", err
		}
	}
	if game.Outcome() != chess.NoOutcome {
		return "", nil
	}
	detector, err := app.studyDetector()
	if err != nil {
		return "", err
	}
	return detector.TrainingReply(ctx, game.Position())
}

func (app *App) TrainingStats() (storage.TrainingStats, error) {
	if app.storageErr != nil {
		return storage.TrainingStats{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.TrainingStats(ctx)
}

func (app *App) TrainingHistory() (storage.TrainingHistory, error) {
	if app.storageErr != nil {
		return storage.TrainingHistory{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.TrainingHistory(ctx, time.Now())
}
