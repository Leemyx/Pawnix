package main

import (
	"os"
	"testing"
	"time"

	"chessnexus/internal/engine"
)

func TestAnalysisLabSwitchesAndVerifiesPatricia(t *testing.T) {
	stockfishPath, patriciaPath := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH"), os.Getenv("CHESS_NEXUS_TEST_PATRICIA")
	if stockfishPath == "" || patriciaPath == "" {
		t.Skip("local engine paths required")
	}
	sf := engine.DefaultConfig()
	sf.Path, sf.Depth, sf.Threads = stockfishPath, 8, 1
	pa := engine.DefaultPatriciaConfig()
	pa.Path, pa.Depth, pa.Threads = patriciaPath, 8, 1
	stockfish := engine.New(sf)
	patricia := engine.NewPatricia(pa, false)
	defer stockfish.Close()
	defer patricia.Close()
	app := App{ctx: t.Context(), engine: stockfish, patricia: patricia}
	status, err := app.ActivateAnalysisEngine("Patricia")
	if err != nil || status.Kind != "checking" {
		t.Fatalf("activation: %+v %v", status, err)
	}
	const fen = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	id, err := app.StartEngineAnalysis("Patricia", fen, 20, status.Revision)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		result, err := app.EngineAnalysis("Patricia", id)
		if err != nil || result.State == "error" || time.Now().After(deadline) {
			t.Fatalf("Patricia: %+v %v", result, err)
		}
		if result.State == "complete" {
			if len(result.Lines) != 3 {
				t.Fatal("expected 3 Patricia lines")
			}
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	verified, err := app.VerifyEngineAnalysis("Patricia", id, fen, 20)
	if err != nil || len(verified) < 3 {
		t.Fatalf("verification: %+v %v", verified, err)
	}
	if err := app.StopEngineAnalysis("Patricia", id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := app.VerifyEngineAnalysis("Patricia", id, fen, 20); err == nil {
		t.Fatal("stale verification accepted")
	}
}
