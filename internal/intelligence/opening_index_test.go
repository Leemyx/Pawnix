package intelligence

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

const completedPGN = "[Result \"1-0\"]\n\n"

const najdorf = "1. e4 c5 2. Nf3 d6 3. d4 cxd4 4. Nxd4 Nf6 5. Nc3 a6"

func openingFixture(t *testing.T, pgn string) (*chess.Game, []string) {
	t.Helper()
	load, err := chess.PGN(strings.NewReader(completedPGN + pgn))
	if err != nil {
		t.Fatal(err)
	}
	game := chess.NewGame(load)
	moves := make([]string, len(game.Moves()))
	for i, move := range game.Moves() {
		moves[i] = uci.Encode(game.Positions()[i], move)
	}
	return game, moves
}

func equalOpeningAnalyzer(t *testing.T, positions []*chess.Position, moves []string, noisyPly int) engine.Analyzer {
	t.Helper()
	return analysisFunc(func(_ context.Context, request engine.Search) (engine.Analysis, error) {
		for i, name := range moves {
			pos := positions[i]
			if pos.String() != request.FEN {
				continue
			}
			candidates := []string{name}
			for move := range pos.ValidMovesIter {
				other := uci.Encode(pos, &move)
				if other != name {
					candidates = append(candidates, other)
				}
			}
			if i == noisyPly {
				candidates[0], candidates[1] = candidates[1], candidates[0]
			}
			lines := make([]engine.Line, request.Lines)
			for rank := range lines {
				score := engine.Score{Kind: "cp"}
				if i == noisyPly && candidates[rank] == name {
					score.Value = relative(pos.Turn(), engine.Score{Value: -100})
				}
				lines[rank] = engine.Line{Rank: rank + 1, Depth: min(request.Depth, DefaultOptions().ProbeDepth), Score: score, Moves: []string{candidates[rank]}}
			}
			return engine.Analysis{Lines: lines}, nil
		}
		t.Fatalf("unexpected opening search at %s", request.FEN)
		return engine.Analysis{}, nil
	})
}

func TestNajdorfBookAndPersistentOpening(t *testing.T) {
	const pgn = najdorf + " 6. a3 1-0"
	game, moves := openingFixture(t, pgn)
	for _, noisyPly := range []int{-1, 2} {
		detector, err := NewDetector(equalOpeningAnalyzer(t, game.Positions(), moves, noisyPly), DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}
		report, err := detector.ReviewGame(t.Context(), completedPGN+pgn, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := Opening{ECO: "B90", Name: "Sicilian Defense: Najdorf Variation"}
		if report.Opening == nil || *report.Opening != want || report.Moves[9].Opening == nil || *report.Moves[9].Opening != want {
			t.Fatalf("Najdorf metadata: game %+v, ply 10 %+v", report.Opening, report.Moves[9].Opening)
		}
		for i, move := range report.Moves {
			wantBook := i < 10 && i != noisyPly
			if (move.Class == Book) != wantBook || (move.Classification == "book") != wantBook {
				t.Errorf("noisy ply %d, ply %d: %s", noisyPly, i+1, move.Class)
			}
		}
		resumed, err := detector.ResumeGameReview(t.Context(), completedPGN+pgn, report.Moves[:4], nil, nil)
		if err != nil || resumed.Opening == nil || *resumed.Opening != want || resumed.Moves[9].Class != Book {
			t.Fatalf("resumed Najdorf: %+v, %v", resumed.Opening, err)
		}
		data, err := json.Marshal(report)
		if err != nil || !strings.Contains(string(data), `"opening":{"eco":"B90","name":"Sicilian Defense: Najdorf Variation"}`) {
			t.Fatalf("opening JSON missing: %v", err)
		}
		timeline, err := OpeningTimeline(game.Positions()[0].String(), moves)
		if err != nil || len(timeline) != 12 || timeline[0] != nil || timeline[10] == nil || timeline[11] == nil ||
			*timeline[10] != want || *timeline[11] != want {
			t.Fatalf("live opening timeline: %+v, %v", timeline, err)
		}
	}
}

func TestOpeningBookViaQGDTransposition(t *testing.T) {
	for _, pgn := range []string{"1. d4 d5 2. c4 e6 1-0", "1. c4 e6 2. d4 d5 1-0"} {
		game, moves := openingFixture(t, pgn)
		timeline, err := OpeningTimeline(game.Positions()[0].String(), moves)
		if err != nil || timeline[4] == nil || timeline[4].ECO != "D30" || timeline[4].Name != "Queen's Gambit Declined" {
			t.Fatalf("%s: final opening %+v, %v", pgn, timeline[4], err)
		}
		detector, err := NewDetector(equalOpeningAnalyzer(t, game.Positions(), moves, -1), DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}
		report, err := detector.ReviewGame(t.Context(), completedPGN+pgn, nil)
		if err != nil || report.Moves[3].Class != Book {
			t.Fatalf("%s: transposed book classification: %+v, %v", pgn, report.Opening, err)
		}
	}
}

func TestFullReviewDoesNotReenterBook(t *testing.T) {
	const pgn = "1. Nh3 Nh6 2. Ng1 Ng8 3. e4 1-0"
	game, moves := openingFixture(t, pgn)
	detector, err := NewDetector(equalOpeningAnalyzer(t, game.Positions(), moves, -1), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	report, err := detector.ReviewGame(t.Context(), completedPGN+pgn, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Moves[0].Class != Book || report.Moves[1].Class == Book || report.Moves[4].Class == Book ||
		report.Opening == nil || report.Moves[0].Opening == nil || *report.Opening != *report.Moves[0].Opening {
		t.Fatalf("book re-entry or opening rename: %+v", report)
	}
}

func TestStockfishStandardOpeningMovesAreBook(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH for opening verification")
	}
	config := engine.Profiles()[0]
	config.Path, config.Threads = path, 1
	manager := engine.New(config)
	t.Cleanup(manager.Close)
	d, err := NewDetector(manager, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, move := range []string{"e2e4", "d2d4", "c2c4", "g1f3"} {
		review, err := d.ReviewPosition(t.Context(), chess.StartingPosition().String(), move)
		if err != nil || review.Class != Book {
			t.Errorf("%s: %s (%+v), %v", move, review.Class, review.WinChance, err)
		}
	}
	report, err := d.ReviewGame(t.Context(), completedPGN+najdorf+" 1-0", nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, move := range report.Moves {
		if move.Class != Book {
			t.Errorf("Najdorf ply %d: %s (%+v)", i+1, move.Class, move.WinChance)
		}
	}
}
