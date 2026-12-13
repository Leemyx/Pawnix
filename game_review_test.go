package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
	"chessnexus/internal/storage"
)

func TestStockfishReviewResumesAfterReopeningDatabase(t *testing.T) {
	enginePath := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if enginePath == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to exercise persistent review checkpoints")
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "review.db")
	open := func() *storage.Store {
		store, err := storage.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.Close() })
		return store
	}
	newEngine := func() *engine.Manager {
		config := engine.Profiles()[0]
		config.Path = enginePath
		manager := engine.New(config)
		t.Cleanup(manager.Close)
		deadline := time.Now().Add(10 * time.Second)
		for manager.Status().Kind == "checking" && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
		}
		if status := manager.Status(); status.Kind != "ready" {
			t.Fatalf("Stockfish: %+v", status)
		}
		return manager
	}
	const pgn = "[Result \"0-1\"]\n\n1. f3 e5 2. g4 Qh4# 0-1"
	store := open()
	game, err := store.SaveGames(ctx, []storage.GameInput{{
		Result: "0-1", InitialFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		PGN: pgn, Moves: []string{"f2f3", "e7e5", "g2g4", "d8h4"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	app := &App{ctx: ctx, store: store, engine: newEngine()}
	_, err = app.reviewSavedGame("first", game.FirstID, false, func(done, _ int) {
		if done == 2 {
			app.CancelStudyTask("first")
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("paused review returned %v", err)
	}
	if report, err := app.LoadSavedGameReview(game.FirstID); err != nil || report != nil {
		t.Fatalf("partial review appeared as complete: %+v, %v", report, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	app = &App{ctx: ctx, store: open(), engine: newEngine()}
	if count, err := app.SavedGameReviewProgress(game.FirstID, true); err != nil || count != 0 {
		t.Fatalf("fast review reused full checkpoints: %d, %v", count, err)
	}
	if count, err := app.SavedGameReviewProgress(game.FirstID, false); err != nil || count != 2 {
		t.Fatalf("visible saved progress = %d, %v", count, err)
	}
	status := app.engine.Status()
	options := app.studyOptions(status.Config)
	signature, err := reviewSignature(pgn, status, options)
	if err != nil {
		t.Fatal(err)
	}
	checkpoints, err := app.store.ReviewCheckpoints(ctx, game.FirstID, signature)
	if err != nil || len(checkpoints) != 2 {
		t.Fatalf("expected two saved moves, got %d: %v", len(checkpoints), err)
	}
	options.VerifyDepth++
	changed, err := reviewSignature(pgn, status, options)
	if err != nil || changed == signature {
		t.Fatalf("changed verifier settings reused the same signature: %v", err)
	}
	var steps []int
	result, err := app.reviewSavedGame("resume", game.FirstID, false, func(done, _ int) { steps = append(steps, done) })
	if err != nil || !slices.Equal(steps, []int{2, 3, 4}) || len(result.Moves) != 4 || result.Moves[3].Played.SAN != "Qh4#" {
		t.Fatalf("resumed review: %d moves, progress %v, error %v", len(result.Moves), steps, err)
	}
	first, err := json.Marshal(result.Moves[0])
	if err != nil || string(first) != checkpoints[0] {
		t.Fatalf("resumed result did not preserve the first checkpoint: %v", err)
	}
	if remaining, err := app.store.ReviewCheckpoints(ctx, game.FirstID, signature); err != nil || len(remaining) != 0 {
		t.Fatalf("completed review left %d checkpoints: %v", len(remaining), err)
	}
	if count, err := app.SavedGameReviewProgress(game.FirstID, false); err != nil || count != 0 {
		t.Fatalf("visible progress after completion = %d, %v", count, err)
	}

	drawn, err := app.store.SaveGames(ctx, []storage.GameInput{{
		Result: "1/2-1/2", InitialFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		PGN: "1. e4 e5 1/2-1/2", Moves: []string{"e2e4", "e7e5"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.reviewSavedGame("draw", drawn.FirstID, true, nil); err != nil {
		t.Fatalf("saved draw was rejected: %v", err)
	}
	if report, err := app.LoadSavedGameReview(drawn.FirstID); err != nil || report == nil || len(report.Moves) != 2 {
		t.Fatalf("saved draw review: %+v, %v", report, err)
	}
}

func TestLoadSavedGameReviewWithoutEngineAfterReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "review.db")
	store, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	game, err := store.SaveGames(ctx, []storage.GameInput{{
		White: "Learner", Black: "Opponent", Result: "1-0",
		InitialFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		PGN:        "[Result \"1-0\"]\n\n1. e4 1-0", Moves: []string{"e2e4"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	candidate := &intelligence.Candidate{UCI: "e2e4", SAN: "e4", Depth: 12, Variation: []string{"e4"}}
	result := intelligence.GameReview{
		Moves:  []intelligence.Review{{Class: intelligence.Best, Played: candidate, Best: candidate, AlgorithmVersion: intelligence.ClassificationVersion}},
		Source: &intelligence.GameReviewSource{Engine: "Stockfish test build", Config: engine.DefaultConfig()},
	}
	report, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	metrics := []storage.ReviewMetrics{{Side: "w", Phase: "opening", Moves: 1}}
	if err := store.SaveCompletedGameReview(ctx, game.FirstID, metrics, string(report)); err != nil {
		t.Fatal(err)
	}
	invalid := []storage.ReviewMetrics{{Side: "invalid", Phase: "opening", Moves: 1}}
	if err := store.SaveCompletedGameReview(ctx, game.FirstID, invalid, "{}"); err == nil {
		t.Fatal("invalid replacement metrics were accepted")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	app := App{ctx: ctx, store: reopened}
	saved, err := app.LoadSavedGameReview(game.FirstID)
	if err != nil || saved == nil || saved.Source == nil || saved.Source.Engine != result.Source.Engine ||
		saved.Source.Config != result.Source.Config || len(saved.Moves) != 1 || saved.Moves[0].Played.UCI != "e2e4" {
		t.Fatalf("restored review = %+v, %v", saved, err)
	}
	if missing, err := app.LoadSavedGameReview(game.FirstID + 1); err != nil || missing != nil {
		t.Fatalf("unexpected missing review result: %+v, %v", missing, err)
	}
	if counts, err := reopened.GameCounts(ctx); err != nil || counts.Reviewed != 1 {
		t.Fatalf("metrics no longer match the saved report: %+v, %v", counts, err)
	}
	result.Moves[0].AlgorithmVersion = "expected-points-v2"
	stale, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.SaveCompletedGameReview(ctx, game.FirstID, metrics, string(stale)); err != nil {
		t.Fatal(err)
	}
	if saved, err := app.LoadSavedGameReview(game.FirstID); err != nil || saved != nil {
		t.Fatalf("outdated review remained visible: %+v, %v", saved, err)
	}
}
