package main

import (
	"os"
	"testing"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
)

func BenchmarkReviewSpeed(b *testing.B) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		b.Skip("requires Stockfish")
	}
	const pgn = "[Result \"1/2-1/2\"]\n\n1. e4 e5 2. Nf3 Nc6 3. Bb5 a6 4. Ba4 Nf6 5. O-O Be7 6. Re1 b5 1/2-1/2"
	for _, fast := range []bool{true, false} {
		name := "Balanced"
		if fast {
			name = "Fast"
		}
		b.Run(name, func(b *testing.B) {
			config := engine.DefaultConfig()
			config.Path = path
			manager := engine.New(config)
			defer manager.Close()
			opts := new(App).gameReviewOptions(config, fast)
			detector, err := intelligence.NewDetector(manager, opts)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				result, err := detector.ReviewGame(b.Context(), pgn, nil)
				if err != nil || len(result.Moves) != 12 {
					b.Fatalf("review: %d moves, %v", len(result.Moves), err)
				}
				provisional := 0
				for _, move := range result.Moves {
					if move.Confidence == "provisional" || move.Class == intelligence.Unclassified {
						provisional++
					}
				}
				b.ReportMetric(float64(provisional), "uncertain")
			}
		})
	}
}

func TestFastReviewBudget(t *testing.T) {
	app := new(App)
	for _, cfg := range engine.Profiles() {
		full := app.gameReviewOptions(cfg, false)
		quick := app.gameReviewOptions(cfg, true)
		if full.VerifyDepth != cfg.Depth || full.VerifyMS != cfg.TimeMS {
			t.Fatal("configured search changed")
		}
		if quick.ProbeDepth != 12 || quick.VerifyDepth != 14 || quick.CandidateLines != 2 || quick.ProbeMS != 250 || quick.VerifyMS != 750 {
			t.Fatalf("fast settings: %+v", quick)
		}
		quick.ProbeDepth, quick.VerifyDepth, quick.CandidateLines, quick.ProbeMS, quick.VerifyMS = full.ProbeDepth, full.VerifyDepth, full.CandidateLines, full.ProbeMS, full.VerifyMS
		if quick != full {
			t.Fatal("fast mode changed grading settings")
		}
	}
}
