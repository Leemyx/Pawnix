package main

import (
	"context"
	"errors"
	"slices"

	"chessnexus/internal/engine"
)

func (app *App) analysisEngine(name string) (*engine.Manager, error) {
	switch name {
	case "Stockfish":
		return app.engine, nil
	case "Patricia":
		return app.patricia, nil
	case "Lc0":
		return app.lc0, nil
	case "Maia":
		return app.maia, nil
	default:
		return nil, errors.New("unknown analysis engine")
	}
}

func (app *App) ActivateAnalysisEngine(name string) (engine.Status, error) {
	manager, err := app.analysisEngine(name)
	if err != nil {
		return engine.Status{}, err
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()
	status := manager.Status()
	if status.Kind != "disabled" {
		return status, nil
	}
	if name == "Maia" && status.Config.Path == "" {
		status.Config.Path = app.lc0.Status().Config.Path
	}
	// Selecting an engine explicitly is sufficient to start it. Its path
	// and optional weights are resolved by the same adapter used by Settings.
	return manager.ConfigureEnabled(status.Config, true), nil
}

func (app *App) StartEngineAnalysis(name, fen string, legalMoves, revision int) (int, error) {
	manager, err := app.analysisEngine(name)
	if err != nil {
		return 0, err
	}
	app.verifyMu.Lock()
	defer app.verifyMu.Unlock()
	if app.taskCancel != nil {
		if app.taskExclusive {
			return 0, errors.New("completed game analysis is running")
		}
		app.taskCancel()
		app.taskCancel = nil
	}
	if app.verifyStop != nil {
		app.verifyStop()
		app.verifyStop = nil
	}
	id, err := manager.Start(fen, legalMoves, revision)
	if err == nil {
		app.activeName, app.activeID = name, id
	}
	return id, err
}

func (app *App) EngineAnalysis(name string, id int) (engine.Analysis, error) {
	manager, err := app.analysisEngine(name)
	if err != nil {
		return engine.Analysis{}, err
	}
	return manager.Result(id), nil
}

func (app *App) StopEngineAnalysis(name string, id int, discard bool) error {
	manager, err := app.analysisEngine(name)
	if err != nil {
		return err
	}
	manager.Stop(id, discard)
	app.cancelEngineVerification(name, id)
	return nil
}

func (app *App) cancelEngineVerification(name string, id int) {
	app.verifyMu.Lock()
	defer app.verifyMu.Unlock()
	if app.verifyStop != nil && (name == "" || (name == app.verifyName && id == app.verifyID)) {
		app.verifyStop()
		app.verifyStop = nil
	}
}

func (app *App) VerifyEngineAnalysis(name string, id int, fen string, legalMoves int) ([]engine.Line, error) {
	manager, err := app.analysisEngine(name)
	if err != nil {
		return nil, err
	}
	app.verifyMu.Lock()
	result := manager.Result(id)
	if app.taskCancel != nil || app.activeName != name || app.activeID != id || result.State != "complete" || len(result.Lines) == 0 {
		app.verifyMu.Unlock()
		return nil, errors.New("analysis is no longer current")
	}
	if app.verifyStop != nil {
		app.verifyStop()
	}
	ctx, cancel := context.WithCancel(app.ctx)
	app.verifyStop, app.verifyName, app.verifyID = cancel, name, id
	app.verifyMu.Unlock()
	defer cancel()

	roots := make([]string, 0, len(result.Lines))
	for _, line := range result.Lines {
		if len(line.Moves) > 0 {
			roots = append(roots, line.Moves[0])
		}
	}
	// Include Stockfish's unrestricted best move even when the other
	// engine missed it. Compare the entire set under the same search.
	best, err := app.engine.Analyze(ctx, engine.Search{FEN: fen, LegalMoves: legalMoves, Lines: 1})
	if err != nil {
		return nil, err
	}
	if len(best.Lines) == 0 || len(best.Lines[0].Moves) == 0 {
		return nil, engine.ErrIncompleteSearch
	}
	bestMove := best.Lines[0].Moves[0]
	if len(roots) == 1 && roots[0] == bestMove {
		// The unrestricted search already evaluated the entire requested set.
		return best.Lines, nil
	}
	if !slices.Contains(roots, bestMove) {
		if len(roots) == 5 {
			roots = roots[:4]
		}
		roots = append(roots, bestMove)
	}
	verified, err := app.engine.Analyze(ctx, engine.Search{FEN: fen, LegalMoves: legalMoves, RootMoves: roots, Lines: len(roots)})
	if err != nil {
		return nil, err
	}
	// Preserve the objectively forced continuation when the shorter
	// combined search fails to reproduce the mate.
	if len(verified.Lines) == 0 ||
		(best.Lines[0].Score.Kind == "mate" && verified.Lines[0].Score.Kind != "mate") {
		return best.Lines, nil
	}
	return verified.Lines, nil
}
