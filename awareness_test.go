package main

import (
	"os"
	"slices"
	"testing"

	"chessnexus/internal/engine"
)

func TestAwarenessContinuationRejectsUnavailablePositions(t *testing.T) {
	app := App{ctx: t.Context()}
	for _, fen := range []string{"not a FEN", "7k/6Q1/5K2/8/8/8/8/8 b - - 0 1"} {
		if _, err := app.BoardAwarenessContinuation("invalid", fen); err == nil {
			t.Fatalf("accepted %q", fen)
		}
	}
}

func TestAwarenessContinuationUsesLocalStockfish(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to test the on-demand continuation")
	}
	config := engine.Profiles()[0]
	config.Path = path
	manager := engine.New(config)
	defer manager.Close()
	app := App{ctx: t.Context(), engine: manager}
	const fen = "8/8/8/8/8/5k2/5q2/7K b - - 0 1"
	line, err := app.BoardAwarenessContinuation("solution", fen)
	if err != nil || !slices.Equal(line, []string{"f2g2"}) {
		t.Fatalf("line=%v, err=%v", line, err)
	}
}
