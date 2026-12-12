package intelligence

import (
	"context"
	"errors"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"chessnexus/internal/engine"
)

const foolsMate = "1. f3 e5 2. g4 Qh4# 0-1"

func TestResumeExcludesProvisionalPrecision(t *testing.T) {
	loss, zero := 500, 0
	saved := []Review{
		{Class: Blunder, Played: &Candidate{UCI: "e2e4"}, Best: &Candidate{}, Confidence: "provisional", LossCP: &loss, WinChance: &ExpectedPoints{Loss: .5}},
		{Class: Best, Played: &Candidate{UCI: "e7e5"}, Best: &Candidate{}, Confidence: "verified", LossCP: &zero},
	}
	d, _ := NewDetector(incompleteAnalyzer{}, DefaultOptions())
	result, err := d.ResumeGameReview(t.Context(), "1. e4 e5 1/2-1/2", saved, nil, nil)
	if err != nil || result.ScoredPlies != 1 || result.Precision == nil || *result.Precision != 100 || saved[0].PriorChance() != nil {
		t.Fatalf("provisional evidence leaked into resumed metrics: %+v %v", result, err)
	}
}

func TestStockfishWarmReview(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("requires Stockfish")
	}
	config := engine.Profiles()[0]
	config.Path = path
	manager := engine.New(config)
	t.Cleanup(manager.Close)
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 8, 12
	var requests, hits int
	d, err := NewDetector(analysisFunc(func(ctx context.Context, search engine.Search) (engine.Analysis, error) {
		requests++
		result, err := manager.Analyze(ctx, search)
		if result.Cached {
			hits++
		}
		return result, err
	}), opts)
	if err != nil {
		t.Fatal(err)
	}
	var cold []Class
	for run := range 2 {
		requests, hits = 0, 0
		start := time.Now()
		report, err := d.ReviewGame(t.Context(), foolsMate, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("review run=%d requests=%d hits=%d elapsed=%v", run, requests, hits, time.Since(start))
		var labels []Class
		for _, move := range report.Moves {
			labels = append(labels, move.Class)
		}
		if run == 0 {
			cold = labels
		} else if requests == 0 || hits != requests || !slices.Equal(labels, cold) {
			t.Fatalf("warm review diverged: %v vs %v", labels, cold)
		}
	}
}

func TestGameReviewCancellationAndUnfinishedGame(t *testing.T) {
	opts := DefaultOptions()
	probes := 0
	detector, err := NewDetector(analysisFunc(func(ctx context.Context, _ engine.Search) (engine.Analysis, error) {
		probes++
		return engine.Analysis{}, ctx.Err()
	}), opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := detector.ReviewGame(t.Context(), "1. e4 e5 *", nil); err == nil {
		t.Fatal("review accepted an unfinished game")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if _, err := detector.ReviewGame(ctx, foolsMate, func(_, _ int) { cancel() }); !errors.Is(err, context.Canceled) || probes != 0 {
		t.Fatalf("canceled review performed %d searches: %v", probes, err)
	}
}

func TestStockfishCompleteGameReview(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to review a complete game")
	}
	config := engine.Profiles()[0]
	config.Path, config.Threads = path, 1
	manager := engine.New(config)
	t.Cleanup(manager.Close)
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 8, 12
	detector, err := NewDetector(manager, opts)
	if err != nil {
		t.Fatal(err)
	}
	var steps []int
	result, err := detector.ReviewGame(t.Context(), foolsMate, func(done, total int) {
		steps = append(steps, done)
		if total != 4 {
			t.Errorf("total = %d", total)
		}
	})
	if err != nil || len(result.Moves) != 4 || !slices.Equal(steps, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("review = %+v, progress = %v, error = %v", result, steps, err)
	}
	last := result.Moves[3]
	if last.Played.SAN != "Qh4#" || last.Played.Score.Kind != "mate" || last.Played.Score.Value != -1 || last.LossCP != nil {
		t.Fatalf("final move = %+v, score = %+v", last, last.Played.Score)
	}
	if result.ScoredPlies < 1 || result.ScoredPlies >= 4 || result.Precision == nil || *result.Precision < 0 || *result.Precision > 100 {
		t.Fatalf("invalid precision = %+v", result)
	}
	seen := make(map[string]bool)
	scored, quality := 0, 0.0
	for _, row := range result.Metrics {
		if row.Phase != "opening" || row.Moves != 2 || seen[row.Side] {
			t.Fatalf("unexpected review metrics: %+v", result.Metrics)
		}
		seen[row.Side] = true
		scored += row.Scored
		quality += row.Quality
	}
	if !seen["w"] || !seen["b"] || scored != result.ScoredPlies || math.Abs(quality/float64(scored)-*result.Precision) > 0.0001 {
		t.Fatalf("phase metrics diverge from the complete game: %+v", result.Metrics)
	}
}

func TestReviewCompletedDrawPGN(t *testing.T) {
	detector, err := NewDetector(incompleteAnalyzer{}, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, pgn := range []string{
		"1. e4 e5 1/2-1/2",
		"[Result \"1/2-1/2\"]\n\n1. e4 e5 1/2-1/2 {Draw agreed.}",
		"[Result \"1/2-1/2\"]\n\n1. e4 e5",
	} {
		review, err := detector.ReviewGame(t.Context(), pgn, nil)
		if err != nil || len(review.Moves) != 2 {
			t.Fatalf("%q: got %d reviews, %v", pgn, len(review.Moves), err)
		}
		if _, err := detector.ReviewCompletedGameMove(t.Context(), pgn, 0); err != nil {
			t.Fatalf("reviewing drawn game move: %v", err)
		}
	}
	for _, pgn := range []string{
		"1. e4 e5 {This variation can end 1/2-1/2}",
		"1. e4 e5 ; 1/2-1/2",
		"[Result \"1/2-1/2\"]\n\n1. e4 e5 *",
	} {
		if _, err := detector.ReviewGame(t.Context(), pgn, nil); err == nil {
			t.Fatalf("accepted unfinished game %q", pgn)
		}
	}
}
