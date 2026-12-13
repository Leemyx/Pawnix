package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/storage"
)

func TestLoadTrainingExercise(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "practice.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{ctx: ctx, store: store}
	game, err := store.SaveGames(ctx, []storage.GameInput{{White: "Player", Black: "Opponent", Result: "*", InitialFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", PGN: "1. e4 *", Moves: []string{"e2e4"}}})
	if err != nil {
		t.Fatal(err)
	}
	first, err := store.SaveExercise(ctx, game.FirstID, 0, "Opening", "w", "e2e4", `{"solution":"e2e4"}`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.SaveExercise(ctx, game.FirstID, 0, "Best", "w", "d2d4", `{"solution":"d2d4"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := app.LoadTrainingExercise(second); err != nil || got == nil || got.ID != second || got.Solution != "d2d4" {
		t.Fatalf("requested exercise: %+v %v", got, err)
	}
	if got, err := app.NextTrainingReview("Opening"); err != nil || got == nil || got.ID != first {
		t.Fatalf("scheduled exercise: %+v %v", got, err)
	}
	for _, id := range []int64{-1, 0, second + 1} {
		if got, err := app.LoadTrainingExercise(id); err != nil || got != nil {
			t.Fatalf("missing exercise %d: %+v %v", id, got, err)
		}
	}
}

func TestTrainingAlternativesAndReplayWithStockfish(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH for the training integration")
	}
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "training.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	config := engine.Profiles()[0]
	config.Path, config.Threads = path, 1
	manager := engine.New(config)
	defer manager.Close()
	deadline := time.Now().Add(10 * time.Second)
	for manager.Status().Kind == "checking" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if status := manager.Status(); status.Kind != "ready" {
		t.Fatalf("Stockfish: %+v", status)
	}
	const fen = "7k/5Q2/6K1/8/8/8/8/8 w - - 0 1"
	const pgn = "[SetUp \"1\"]\n[FEN \"" + fen + "\"]\n[Result \"1/2-1/2\"]\n\n1. Qe6 1/2-1/2"
	game, err := store.SaveGames(ctx, []storage.GameInput{{White: "Player", Black: "Opponent", Result: "1/2-1/2", InitialFEN: fen, PGN: pgn, Moves: []string{"f7e6"}}})
	if err != nil {
		t.Fatal(err)
	}
	app := App{ctx: ctx, store: store, engine: manager}
	saved, err := app.SaveGameMistakeExercise("save-mistake", game.FirstID, 0)
	if err != nil || saved == nil || saved.Ply != 0 || saved.Played != "Qe6" || saved.Style != "Best" {
		t.Fatalf("save mistake: %+v %v", saved, err)
	}
	if again, err := app.SaveGameMistakeExercise("save-again", game.FirstID, 0); err != nil || again.ID != saved.ID {
		t.Fatalf("duplicate save: %+v %v", again, err)
	}
	if opened, err := app.LoadTrainingExercise(saved.ID); err != nil || opened == nil || opened.ID != saved.ID || opened.Solution != saved.Solution || opened.FEN != fen {
		t.Fatalf("direct practice: %+v %v", opened, err)
	}
	if due, err := app.NextTrainingReview("Best"); err != nil || due == nil || due.ID != saved.ID {
		t.Fatalf("scheduled mistake: %+v %v", due, err)
	}
	if _, err := app.SaveGameMistakeExercise("save-invalid", game.FirstID, 1); err == nil {
		t.Fatal("accepted an out-of-range decision")
	}
	exercise, err := app.GenerateTrainingExercise("generate", game.FirstID, "w", "Endgame")
	if err != nil || exercise == nil {
		t.Fatalf("generate: %+v %v", exercise, err)
	}
	alternative := "f7g7"
	if alternative == exercise.Solution {
		alternative = "f7f8"
	}
	if correct, err := app.SubmitTrainingMove("alternative", exercise.ID, alternative, false); err != nil || !correct {
		t.Fatalf("alternative mate: %t %v", correct, err)
	}
	if correct, err := app.SubmitTrainingMove("stalemate", exercise.ID, "f7e6", false); err != nil || correct {
		t.Fatalf("stalemate: %t %v", correct, err)
	}
	if _, err := app.SubmitTrainingMove("illegal", exercise.ID, "f7a1", false); err == nil {
		t.Fatal("illegal move accepted")
	}
	if reply, err := app.ReplayTrainingReply("terminal", exercise.ID, []string{alternative}); err != nil || reply != "" {
		t.Fatalf("mate replay: %q %v", reply, err)
	}
	if reply, err := app.ReplayTrainingReply("reply", exercise.ID, []string{"f7e7"}); err != nil || reply != "h8g8" {
		t.Fatalf("forced reply: %q %v", reply, err)
	}
}
