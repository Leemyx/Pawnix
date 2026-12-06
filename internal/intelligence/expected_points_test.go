package intelligence

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestExpectedPointsBoundaries(t *testing.T) {
	for _, fixture := range []struct {
		loss  float64
		class Class
	}{
		{0, Excellent}, {.0195, Excellent}, {.02, Good}, {.0495, Good}, {.05, Inaccuracy},
		{.0995, Inaccuracy}, {.10, Mistake}, {.1995, Mistake}, {.20, Blunder},
	} {
		for _, side := range []chess.Color{chess.White, chess.Black} {
			bestWDL := engine.WDL{Win: 0, Draw: 1000, Loss: 0}
			drop := int(fixture.loss*2000 + .5)
			playedWDL := engine.WDL{Draw: 1000 - drop, Loss: drop}
			if side == chess.Black {
				playedWDL.Win, playedWDL.Loss = playedWDL.Loss, playedWDL.Win
			}
			candidates := []Candidate{
				{UCI: "best", Depth: 18, Score: engine.Score{Kind: "cp", Value: 0, WDL: &bestWDL}},
				{UCI: "played", Depth: 18, Score: engine.Score{Kind: "cp", Value: relative(side, engine.Score{Value: -400}), WDL: &playedWDL}},
			}
			opts := DefaultOptions()
			opts.GradingModel = StockfishWDLModel
			review := grade(side, candidates, "played", opts)
			if review.Class != fixture.class || review.ExpectedPoints.Loss != fixture.loss || review.ExpectedPoints.Approximate {
				t.Fatalf("%v at %.4f: %s %+v", side, fixture.loss, review.Class, review.ExpectedPoints)
			}
		}
	}
}

func TestOpeningTransposition(t *testing.T) {
	var entries [2]*Opening
	raw, err := os.ReadFile("testdata/opening_transposition.pgn")
	if err != nil {
		t.Fatal(err)
	}
	samples := strings.Split(strings.TrimSpace(string(raw)), "[Event ")
	if len(samples) != 3 {
		t.Fatal("expected two PGN fixtures")
	}
	for i, sample := range samples[1:] {
		pgn := "[Event " + sample
		load, err := chess.PGN(strings.NewReader(pgn))
		if err != nil {
			t.Fatal(err)
		}
		pos := chess.NewGame(load).Positions()[5]
		entries[i] = lookupOpening(pos, "f8b4")
		if lookupOpening(pos, "a7a5") != nil {
			t.Fatal("unlisted move matched the book")
		}
	}
	if entries[0] == nil || entries[1] == nil || *entries[0] != *entries[1] || entries[0].ECO != "E20" {
		t.Fatalf("transposed opening: %+v, %+v", entries[0], entries[1])
	}
}

type incompleteAnalyzer struct{}

func (incompleteAnalyzer) Analyze(context.Context, engine.Search) (engine.Analysis, error) {
	return engine.Analysis{}, engine.ErrIncompleteSearch
}

func TestForcedAndIncompleteReview(t *testing.T) {
	detector, err := NewDetector(incompleteAnalyzer{}, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	forced := classificationFEN(t, "forced-evasion")
	review, err := detector.ReviewPosition(t.Context(), forced[0], forced[1])
	if err != nil || review.Class != Forced {
		t.Fatalf("forced review: %+v %v", review, err)
	}
	fen := chess.StartingPosition().String()
	review, err = detector.ReviewPosition(t.Context(), fen, "e2e4")
	if err != nil || review.Class != Unclassified {
		t.Fatalf("incomplete review: %+v %v", review, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := detector.ReviewPosition(ctx, fen, "e2e4"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled review: %v", err)
	}
}

func classificationFEN(t *testing.T, name string) [2]string {
	t.Helper()
	raw, err := os.ReadFile("testdata/move_classifications.fen")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range strings.Split(string(raw), "\n") {
		fields := strings.Split(strings.TrimSpace(row), "|")
		if len(fields) == 3 && fields[0] == name {
			return [2]string{fields[1], fields[2]}
		}
	}
	t.Fatalf("missing FEN fixture %s", name)
	return [2]string{}
}

func TestBookDoesNotOverrideSeriousTacticalLoss(t *testing.T) {
	setup := classificationFEN(t, "opening-serious-error")
	book, err := OpeningMove(setup[0], setup[1])
	if err != nil || book == nil || book.Class != Book {
		t.Fatalf("opening fixture: %+v %v", book, err)
	}
	analyzer := analysisFunc(func(_ context.Context, s engine.Search) (engine.Analysis, error) {
		return engine.Analysis{Lines: []engine.Line{
			{Rank: 1, Depth: s.Depth, Score: engine.Score{Kind: "cp", WDL: &engine.WDL{Draw: 1000}}, Moves: []string{"d2d4"}},
			{Rank: 2, Depth: s.Depth, Score: engine.Score{Kind: "cp", Value: -30, WDL: &engine.WDL{Draw: 940, Loss: 60}}, Moves: []string{"g1f3"}},
			{Rank: 3, Depth: s.Depth, Score: engine.Score{Kind: "cp", Value: -300, WDL: &engine.WDL{Draw: 100, Loss: 900}}, Moves: []string{"e2e4"}},
		}}, nil
	})
	detector, err := NewDetector(analyzer, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := detector.ReviewPosition(t.Context(), setup[0], setup[1])
	if err != nil || reviewed.Class != Blunder {
		t.Fatalf("book move concealed serious loss: %+v %v", reviewed, err)
	}
}

func TestGameHistorySearchReachesRoot(t *testing.T) {
	const start = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	history := []string{"g1f3", "g8f6", "f3g1", "f6g8"}
	root := strings.Replace(start, "0 1", "4 3", 1)
	called := false
	analyzer := analysisFunc(func(_ context.Context, s engine.Search) (engine.Analysis, error) {
		called = true
		if s.FEN != root || s.StartFEN != start || strings.Join(s.History, ",") != strings.Join(history, ",") {
			t.Fatalf("history omitted from request: %+v", s)
		}
		return engine.Analysis{}, engine.ErrIncompleteSearch
	})
	detector, err := NewDetector(analyzer, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	result, err := detector.ReviewPositionWithHistory(t.Context(), root, "e2e4", start, history)
	if err != nil || result.Class != Unclassified || !called {
		t.Fatalf("history review: %+v %v", result, err)
	}
	if _, err := detector.ReviewPositionWithHistory(t.Context(), start, "e2e4", start, history); err == nil {
		t.Fatal("accepted mismatched history")
	}
}

func TestStockfishSyzygyExpectedPoints(t *testing.T) {
	path, tables := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH"), os.Getenv("CHESS_NEXUS_TEST_SYZYGY")
	if path == "" || tables == "" {
		t.Skip("set Stockfish and the directory containing KQvK WDL and DTZ files")
	}
	config := engine.Profiles()[0]
	config.Path, config.Tablebases = path, tables
	manager := engine.New(config)
	t.Cleanup(manager.Close)
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 6, 8
	detector, err := NewDetector(manager, opts)
	if err != nil {
		t.Fatal(err)
	}
	review, err := detector.ReviewPosition(t.Context(), "8/8/8/8/4k3/8/1Q6/K7 w - - 0 1", "b2f6")
	if err != nil {
		t.Fatal(err)
	}
	if review.Best == nil || !review.Best.Score.Tablebase || review.ExpectedPoints == nil ||
		review.ExpectedPoints.Best != 1 || review.ExpectedPoints.Loss != 0 || review.ExpectedPoints.Approximate {
		t.Fatalf("tablebase review: %+v", review)
	}
}
