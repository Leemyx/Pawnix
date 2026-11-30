package main

import (
	"os"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestOpponentChoiceUsesCommonDepthAndColor(t *testing.T) {
	lines := []engine.Line{
		{Moves: []string{"e7e5"}, Depth: 8, Score: engine.Score{Kind: "cp", Value: -50}},
		{Moves: []string{"c7c5"}, Depth: 8, Score: engine.Score{Kind: "cp", Value: -10}},
		{Moves: []string{"d7d6"}, Depth: 7, Score: engine.Score{Kind: "cp", Value: -20}},
		{Moves: []string{"a7a5"}, Depth: 8, Score: engine.Score{Kind: "cp", Value: 100}},
		{Moves: []string{"g7g5"}, Depth: 8, Score: engine.Score{Kind: "mate", Value: 3}},
	}
	if got := opponentChoice(lines, true, 1); got != "c7c5" {
		t.Fatalf("level 1 chose %s", got)
	}
	if got := opponentChoice(lines, true, 3); got != "e7e5" {
		t.Fatalf("level 3 chose %s", got)
	}
	lines[0].Score = engine.Score{Kind: "mate", Value: -1}
	if got := opponentChoice(lines, true, 1); got != "e7e5" {
		t.Fatalf("forced mate chose %s", got)
	}
}

func TestOfflinePlayWithStockfish(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to exercise the local opponent")
	}
	config := engine.Profiles()[0]
	config.Path = path
	manager := engine.New(config)
	defer manager.Close()
	deadline := time.Now().Add(10 * time.Second)
	for manager.Status().Kind == "checking" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	app := App{ctx: t.Context(), engine: manager}
	const white = "7k/5Q2/6K1/8/8/8/8/8 w - - 0 1"
	const black = "8/8/8/8/8/6k1/5q2/7K b - - 0 1"
	for i, fen := range []string{white, black} {
		move, err := app.OfflineMove("mate", fen, 1+4*i)
		if err != nil || len(move) != 4 {
			t.Fatalf("offline move %q: %v", move, err)
		}
		setup, err := chess.FEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		game := chess.NewGame(setup)
		if err := game.PushNotationMove(move, chess.UCINotation{}, &chess.PushMoveOptions{ForceMainline: true}); err != nil {
			t.Fatal(err)
		}
		if game.Outcome() != []chess.Outcome{chess.WhiteWon, chess.BlackWon}[i] {
			t.Fatalf("Stockfish missed a forced mate: %s", move)
		}
	}
	if _, err := app.OfflineMove("invalid", white, 0); err == nil {
		t.Fatal("invalid level accepted")
	}
}
