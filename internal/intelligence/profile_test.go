package intelligence

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"

	"chessnexus/internal/engine"
	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

func TestProfileFindsVerifiedForkAndHangingPiece(t *testing.T) {
	cases := []struct {
		fen          string
		best, played []string
		want         []string
	}{
		{"r3k3/8/8/1N6/8/8/8/6K1 w - - 0 20",
			[]string{"b5c7", "e8d7", "c7a8", "d7c6"}, []string{"g1h2", "e8d7", "h2g3"}, []string{"fork", "endgame"}},
		{"4k3/8/8/1b6/8/8/4Q3/6K1 w - - 0 20",
			[]string{"e2b5", "e8d8"}, []string{"g1h2", "b5e2"}, []string{"hanging", "material_loss", "ignored_threat", "endgame"}},
	}
	for _, fixture := range cases {
		setup, err := chess.FEN(fixture.fen)
		if err != nil {
			t.Fatal(err)
		}
		pos := chess.NewGame(setup).Position()
		played, _ := legalMove(pos, fixture.played[0])
		if _, _, err := replay(pos, fixture.best); err != nil {
			t.Fatal(err)
		}
		if _, _, err := replay(pos, fixture.played); err != nil {
			t.Fatal(err)
		}
		review := Review{Best: &Candidate{UCI: fixture.best[0], LineMoves: fixture.best}, Played: &Candidate{UCI: fixture.played[0], LineMoves: fixture.played}}
		found := profileMotifs(pos, played, review, nil)
		for _, key := range fixture.want {
			if found[key] == "" {
				t.Errorf("%s missing %s, got %+v", fixture.fen, key, found)
			}
		}
		if found["time_pressure"] != "" {
			t.Fatal("reported missing clock evidence")
		}
	}
}

func TestProfileReportWindowsAndEvidence(t *testing.T) {
	games := make([]ProfileGameResult, 40)
	for i := range games {
		id := int64(40 - i)
		games[i] = ProfileGameResult{Game: storage.ProfileGame{ID: id}, Analyzed: 24, Decisions: 20, Findings: map[string]ProfileFindings{}}
		if i < 4 || (i >= 20 && i < 28) {
			games[i].Findings["fork"] = ProfileFindings{Count: 1, Severity: 2, Example: ProfileExample{GameID: id}}
			games[i].Findings["middlegame"] = ProfileFindings{Count: 4, Severity: 8}
		}
		if i == 0 {
			games[i].Findings["time_pressure"] = ProfileFindings{Count: 2, Severity: 5}
			games[i].Timed = 24
		}
	}
	report := BuildPlayerProfile("Demo", games)
	if len(report.Weaknesses) != 2 || report.Weaknesses[0].Category != "fork" {
		t.Fatalf("weaknesses = %+v", report.Weaknesses)
	}
	fork := report.Weaknesses[0]
	if fork.Priority != 1 || fork.Games != 4 || fork.Rate != 1 || fork.PreviousRate == nil || *fork.PreviousRate != 2 ||
		fork.Severity != 2 || len(fork.Examples) != 3 || fork.Examples[0].GameID != 40 {
		t.Fatalf("invalid fork report: %+v", fork)
	}
	short := BuildPlayerProfile("Demo", games[:1])
	if short.Weaknesses[0].PreviousRate != nil || short.Weaknesses[0].Priority != 0 ||
		short.Weaknesses[0].Confidence != "Limited sample" {
		t.Fatalf("limited data was overstated: %+v", short.Weaknesses)
	}
}

func TestProfileOnlyAnalyzesPlayerAndValidClockCoverage(t *testing.T) {
	const pgn = "[TimeControl \"300+2\"]\n[Result \"1-0\"]\n\n1. e4 {[%clk 0:00:24.3]} e5 2. Nf3 {[%clk 0:00:03]} Nc6 1-0"
	var positions []string
	analyzer := analysisFunc(func(ctx context.Context, search engine.Search) (engine.Analysis, error) {
		positions = append(positions, search.FEN)
		line := "e2e4"
		if len(positions) == 2 {
			line = "g1f3"
		}
		return engine.Analysis{Lines: []engine.Line{{Depth: 12, Score: engine.Score{Kind: "cp"}, Moves: []string{line}}}}, nil
	})
	detector, err := NewDetector(analyzer, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	var steps []int
	result, err := detector.ProfileGame(t.Context(), storage.ProfileGame{ID: 1, Side: "w"}, pgn, func(done, total int) {
		if total != 2 {
			t.Errorf("total = %d", total)
		}
		steps = append(steps, done)
	})
	if err != nil || result.Analyzed != 2 || result.Decisions != 2 || result.Timed != 1 || len(result.Findings) != 0 ||
		len(positions) != 2 || !slices.Equal(steps, []int{1, 2}) {
		t.Fatalf("profile = %+v, positions = %+v, steps = %+v, error = %v", result, positions, steps, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := detector.ProfileGame(ctx, storage.ProfileGame{Side: "w"}, pgn, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel error = %v", err)
	}
}

func TestStockfishProfileMissedMate(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to verify the profile")
	}
	cfg := engine.Profiles()[0]
	cfg.Path, cfg.Threads = path, 1
	manager := engine.New(cfg)
	t.Cleanup(manager.Close)
	options := DefaultOptions()
	options.ProbeDepth = 10
	detector, err := NewDetector(manager, options)
	if err != nil {
		t.Fatal(err)
	}
	const pgn = "[SetUp \"1\"]\n[FEN \"7k/5Q2/6K1/8/8/8/8/8 w - - 0 1\"]\n[Result \"1/2-1/2\"]\n\n1. Qe6 1/2-1/2"
	result, err := detector.ProfileGame(t.Context(), storage.ProfileGame{ID: 1, Side: "w"}, pgn, nil)
	finding := result.Findings["missed_mate"]
	if err != nil || finding.Count != 1 || !finding.Example.MateSwing || finding.Example.Played != "Qe6" {
		t.Fatalf("profile = %+v, error = %v", result, err)
	}
}
