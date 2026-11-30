package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/storage"
)

func TestPlayerProfilePersistsAndReusesGameEvidence(t *testing.T) {
	enginePath := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if enginePath == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH for the profile persistence integration")
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "profile.db")
	store, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	config := engine.Profiles()[0]
	config.Path, config.Threads = enginePath, 1
	manager := engine.New(config)
	t.Cleanup(manager.Close)
	deadline := time.Now().Add(10 * time.Second)
	for manager.Status().Kind == "checking" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if status := manager.Status(); status.Kind != "ready" {
		t.Fatalf("Stockfish: %+v", status)
	}
	const fen = "7k/5Q2/6K1/8/8/8/8/8 w - - 0 1"
	const pgn = "[White \"Player\"]\n[Black \"Other\"]\n[SetUp \"1\"]\n[FEN \"" + fen + "\"]\n[Result \"1/2-1/2\"]\n\n1. Qe6 1/2-1/2"
	game := storage.GameInput{White: "Player", Black: "Other", Result: "1/2-1/2", InitialFEN: fen, PGN: pgn, Moves: []string{"f7e6"}}
	if _, err := store.SaveGames(ctx, []storage.GameInput{game}); err != nil {
		t.Fatal(err)
	}
	app := App{ctx: ctx, store: store, engine: manager}
	firstPass := 0
	result, err := app.buildPlayerProfile(ctx, "Player", func(progress PlayerProfileProgress) {
		if progress.Moves > 0 {
			firstPass++
		}
	})
	if err != nil || result.Recent.Games != 1 || result.Recent.Decisions != 1 || len(result.Weaknesses) == 0 || firstPass == 0 {
		t.Fatalf("first result = %+v, updates = %d, error = %v", result, firstPass, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	app.store = store
	saved, err := app.PlayerProfile()
	if err != nil || saved == nil || saved.Player != "Player" || len(saved.Weaknesses) != len(result.Weaknesses) {
		t.Fatalf("saved profile = %+v, error = %v", saved, err)
	}
	rerun := 0
	if _, err := app.buildPlayerProfile(ctx, "player", func(progress PlayerProfileProgress) {
		if progress.Moves > 0 {
			rerun++
		}
	}); err != nil || rerun != 0 {
		t.Fatalf("cached refresh searched %d games: %v", rerun, err)
	}
}
