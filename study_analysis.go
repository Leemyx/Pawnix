package main

import (
	"context"
	"errors"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
)

func (app *App) beginStudyTask(id string) (context.Context, func(), error) {
	return app.startStudyTask(id, 2*time.Minute, false)
}

func (app *App) startStudyTask(id string, timeout time.Duration, exclusive bool) (context.Context, func(), error) {
	if len(id) < 1 || len(id) > 80 {
		return nil, nil, errors.New("invalid analysis request")
	}
	app.verifyMu.Lock()
	defer app.verifyMu.Unlock()
	if app.taskCancel != nil {
		app.taskCancel()
	}
	if app.verifyStop != nil {
		app.verifyStop()
		app.verifyStop = nil
	}
	if exclusive && app.activeName != "" {
		if manager, err := app.analysisEngine(app.activeName); err == nil {
			manager.Stop(app.activeID, true)
		}
		app.activeName, app.activeID = "", 0
	}
	ctx, cancel := context.WithTimeout(app.ctx, timeout)
	app.taskExclusive = exclusive
	app.taskID, app.taskCancel = id, cancel
	done := func() {
		cancel()
		app.verifyMu.Lock()
		defer app.verifyMu.Unlock()
		if app.taskID == id {
			app.taskCancel = nil
		}
	}
	return ctx, done, nil
}

func (app *App) CancelStudyTask(id string) {
	app.verifyMu.Lock()
	defer app.verifyMu.Unlock()
	if app.taskID == id && app.taskCancel != nil {
		app.taskCancel()
		app.taskCancel = nil
	}
}

func (app *App) studyDetector() (*intelligence.Detector, error) {
	return intelligence.NewDetector(app.engine, app.studyOptions(app.engine.Status().Config))
}

func (app *App) studyOptions(config engine.Config) intelligence.Options {
	opts := intelligence.DefaultOptions()
	// Preferences can fall back to defaults when local storage is unavailable.
	settings, _ := app.BrilliancePreferences()
	opts.InvestmentCP, opts.NearBestCP = settings.InvestmentCP, settings.NearBestCP
	opts.Rating, opts.Experience = settings.Rating, settings.Experience
	opts.ProbeDepth = max(1, min(config.Depth-2, 14))
	opts.VerifyDepth = max(opts.ProbeDepth+1, config.Depth)
	opts.ProbeMS = min(1500, config.TimeMS)
	opts.VerifyMS = config.TimeMS
	return opts
}

func (app *App) CompareStudyPosition(id, fen string, profile intelligence.StyleProfile) (intelligence.Comparison, error) {
	ctx, done, err := app.beginStudyTask(id)
	if err != nil {
		return intelligence.Comparison{}, err
	}
	defer done()
	detector, err := app.studyDetector()
	if err != nil {
		return intelligence.Comparison{}, err
	}
	var sources []intelligence.Source
	for _, source := range []struct {
		name    string
		manager *engine.Manager
	}{{"Patricia", app.patricia}, {"Lc0", app.lc0}, {"Maia", app.maia}} {
		if source.manager != nil && source.manager.Status().Kind == "ready" {
			sources = append(sources, intelligence.Source{Name: source.name, Analyzer: source.manager})
		}
	}
	result, err := detector.Compare(ctx, fen, profile, sources)
	app.verifyMu.Lock()
	if err == nil && ctx.Err() == nil && app.taskID == id {
		app.lastCompare = &verifiedComparison{fen: fen, style: string(profile.Style), moves: result.Moves}
	}
	app.verifyMu.Unlock()
	return result, err
}

func (app *App) ReviewStudyMove(id, fen, played string) (intelligence.Review, error) {
	ctx, done, err := app.beginStudyTask(id)
	if err != nil {
		return intelligence.Review{}, err
	}
	defer done()
	detector, err := app.studyDetector()
	if err != nil {
		return intelligence.Review{}, err
	}
	result, err := detector.ReviewPosition(ctx, fen, played)
	app.verifyMu.Lock()
	if err == nil && ctx.Err() == nil && app.taskID == id {
		app.lastReview = &verifiedReview{fen: fen, played: played, review: result}
	}
	app.verifyMu.Unlock()
	return result, err
}
