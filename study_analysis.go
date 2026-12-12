package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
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
	app.taskGeneration++
	generation := app.taskGeneration
	app.taskID, app.taskCancel = id, cancel
	done := func() {
		cancel()
		app.verifyMu.Lock()
		defer app.verifyMu.Unlock()
		if app.taskGeneration == generation {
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
	opts.Thresholds = settings.ExpectedPoints
	opts.GradingModel = settings.GradingModel
	opts.CandidateLines = min(3, max(2, config.MultiPV))
	opts.VerifyDepth = max(2, config.Depth)
	opts.ProbeDepth = max(1, opts.VerifyDepth-2)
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
	if err == nil && (ctx.Err() != nil || app.taskID != id) {
		err = context.Canceled
	}
	if err == nil {
		app.lastCompare = &verifiedComparison{fen: fen, style: string(profile.Style), moves: result.Moves}
	}
	app.verifyMu.Unlock()
	return result, err
}

func (app *App) ReviewStudyMove(id, fen, played string) (intelligence.Review, error) {
	return app.reviewStudyMove(id, fen, played, "", nil)
}

func (app *App) ReviewStudyMoveWithHistory(id, fen, played, initial string, history []string) (intelligence.Review, error) {
	return app.reviewStudyMove(id, fen, played, initial, history)
}

func studyPrefix(settings, initial string, moves []string) [32]byte {
	data, _ := json.Marshal([]any{settings, initial, moves})
	return sha256.Sum256(data)
}

func decodeStudyReview(raw, played string) (intelligence.Review, bool) {
	var r intelligence.Review
	if json.Unmarshal([]byte(raw), &r) != nil || r.AlgorithmVersion != intelligence.ClassificationVersion ||
		!r.Stable() || r.Class == "" || r.Played == nil || r.Played.UCI != played ||
		r.Classification != strings.ToLower(string(r.Class)) {
		return intelligence.Review{}, false
	}
	if r.Class == intelligence.Forced {
		return r, r.Confidence == "legal"
	}
	if r.Best == nil || r.Best.UCI == "" || r.Best.Depth != r.Played.Depth || r.Played.Depth < 4 ||
		r.WinChance == nil || r.ExpectedPoints == nil || r.Accuracy == nil ||
		(r.Confidence != "standard" && r.Confidence != "verified") {
		return intelligence.Review{}, false
	}
	for _, p := range []*intelligence.ExpectedPoints{r.WinChance, r.ExpectedPoints} {
		if p.Best < 0 || p.Best > 1 || p.Played < 0 || p.Played > 1 || p.Loss < 0 || p.Loss > 1 {
			return intelligence.Review{}, false
		}
	}
	return r, true
}

func (app *App) reviewStudyMove(id, fen, played, initial string, history []string) (intelligence.Review, error) {
	ctx, done, err := app.startStudyTask(id, 2*time.Minute, initial != "")
	if err != nil {
		return intelligence.Review{}, err
	}
	defer done()
	status := app.engine.Status()
	options := app.studyOptions(status.Config)
	detector, err := intelligence.NewDetector(app.engine, options)
	if err != nil {
		return intelligence.Review{}, err
	}
	settings, signatureErr := reviewSignature("study", status, options)
	var previous *intelligence.ExpectedPoints
	if initial != "" && len(history) > 0 && signatureErr == nil {
		key := studyPrefix(settings, initial, history)
		app.verifyMu.Lock()
		chance, found := app.studyChances[key]
		app.verifyMu.Unlock()
		if found {
			previous = &chance
			ctx = intelligence.WithPriorChance(ctx, previous)
		}
	}
	payload, _ := json.Marshal([]any{settings, fen, played, initial, history, previous})
	signature := fmt.Sprintf("%x", sha256.Sum256(payload))
	var result intelligence.Review
	var hit bool
	if signatureErr == nil && app.store != nil {
		if evidence, cacheErr := app.store.MoveClassification(ctx, signature); cacheErr == nil {
			result, hit = decodeStudyReview(evidence, played)
			if !hit {
				log.Print("Discarding invalid study review cache entry")
			}
		} else if !errors.Is(cacheErr, sql.ErrNoRows) && ctx.Err() == nil {
			log.Printf("Study review cache read failed: %v", cacheErr)
		}
	}
	if !hit {
		if initial != "" {
			result, err = detector.ReviewPositionWithHistory(ctx, fen, played, initial, history)
		} else {
			result, err = detector.ReviewPosition(ctx, fen, played)
		}
		if err == nil && status.Kind == "ready" {
			result.Analysis = &intelligence.GameReviewSource{Engine: status.Name, Config: status.Config, Options: options, SavedAt: time.Now().UTC().Format(time.RFC3339)}
		}
		if err == nil && ctx.Err() == nil && signatureErr == nil && app.store != nil &&
			result.Stable() && app.engine.Status().Revision == status.Revision {
			if evidence, marshalErr := json.Marshal(result); marshalErr == nil {
				if saveErr := app.store.SaveMoveClassification(ctx, signature, string(evidence)); saveErr != nil && ctx.Err() == nil {
					log.Printf("Study review cache write failed: %v", saveErr)
				}
			}
		}
	}
	if err == nil {
		err = ctx.Err()
	}
	if err == nil && app.engine.Status().Revision != status.Revision {
		err = errors.New("Stockfish settings changed during the review. Start the analysis again.")
	}
	app.verifyMu.Lock()
	if err == nil && ctx.Err() == nil && app.taskID == id {
		if initial != "" && signatureErr == nil {
			key := studyPrefix(settings, initial, append(slices.Clone(history), played))
			if app.studyChances == nil || len(app.studyChances) >= 2048 {
				app.studyChances = make(map[[32]byte]intelligence.ExpectedPoints)
			}
			delete(app.studyChances, key)
			if chance := result.PriorChance(); chance != nil {
				app.studyChances[key] = *chance
			}
		}
		app.lastReview = &verifiedReview{fen: fen, played: played, review: result}
	}
	app.verifyMu.Unlock()
	return result, err
}
