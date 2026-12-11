package main

import (
	"errors"
	"slices"
	"time"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

// BoardAwarenessContinuation runs only after the user requests a solution.
func (app *App) BoardAwarenessContinuation(id, fen string) ([]string, error) {
	setup, err := chess.FEN(fen)
	if err != nil {
		return nil, err
	}
	legal := len(chess.NewGame(setup).Position().ValidMovesUnsafe())
	if legal == 0 {
		return nil, errors.New("there are no legal moves to demonstrate")
	}
	ctx, done, err := app.startStudyTask(id, 4*time.Second, false)
	if err != nil {
		return nil, err
	}
	defer done()
	config := app.engine.Status().Config
	result, err := app.engine.Analyze(ctx, engine.Search{
		FEN: fen, LegalMoves: legal, Lines: 1, Depth: min(config.Depth, 14), TimeMS: min(config.TimeMS, 1200),
	})
	if err != nil {
		return nil, err
	}
	if len(result.Lines) != 1 || len(result.Lines[0].Moves) == 0 {
		return nil, errors.New("Stockfish did not return a complete continuation")
	}
	return slices.Clone(result.Lines[0].Moves[:min(6, len(result.Lines[0].Moves))]), nil
}
