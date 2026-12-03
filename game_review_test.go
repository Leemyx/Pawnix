package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
	"chessnexus/internal/storage"
)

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
		Moves:  []intelligence.Review{{Class: intelligence.Best, Played: candidate, Best: candidate}},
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
}
