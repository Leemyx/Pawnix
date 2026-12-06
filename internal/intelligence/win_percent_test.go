package intelligence

import (
	"context"
	"math"
	"strings"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestWinPercentMoverNormalization(t *testing.T) {
	for _, tc := range []struct {
		side  chess.Color
		score engine.Score
		want  int
	}{
		{chess.White, engine.Score{Kind: "cp", Value: 86}, 86},
		{chess.Black, engine.Score{Kind: "cp", Value: 86}, -86},
		{chess.White, engine.Score{Kind: "mate", Value: 1}, 9990},
		{chess.Black, engine.Score{Kind: "mate", Value: 1}, -9990},
		{chess.Black, engine.Score{Kind: "mate", Value: -5}, 9950},
		{chess.White, engine.Score{Kind: "cp", Value: 20000}, 10000},
	} {
		if got := normalizeToMover(tc.side, tc.score); got != tc.want {
			t.Errorf("%v %+v: got %d, want %d", tc.side, tc.score, got, tc.want)
		}
	}
	if winProb(0) != .5 || math.Abs(winProb(-100)+winProb(100)-1) > 1e-12 {
		t.Fatal("Win% must be symmetric around a draw")
	}
	best := Candidate{UCI: "e2e4", Score: engine.Score{Kind: "cp", Value: 70}}
	noisy := Candidate{UCI: best.UCI, Score: engine.Score{Kind: "cp", Value: -70}}
	if winComparison(chess.White, best, noisy).Loss != 0 {
		t.Fatal("the preferred move inherited search variance")
	}
}

func TestWinPercentPriority(t *testing.T) {
	opts := DefaultOptions()
	best := Candidate{UCI: "best", Depth: opts.VerifyDepth, Score: engine.Score{Kind: "cp", Value: 0}}
	played := Candidate{UCI: "played", Depth: opts.VerifyDepth, Score: engine.Score{Kind: "cp", Value: -10}}
	for _, tc := range []struct {
		loss float64
		want Class
	}{
		{.005, Best}, {.005000001, Excellent}, {.02, Excellent}, {.020000001, Good},
		{.05, Good}, {.050000001, Inaccuracy}, {.10, Inaccuracy},
		{.100000001, Mistake}, {.20, Mistake}, {.200000001, Blunder},
	} {
		if got := winPercentGrade(chess.White, []Candidate{best, played}, played, ExpectedPoints{Loss: tc.loss}, opts, nil); got != tc.want {
			t.Errorf("%.9f: got %s, want %s", tc.loss, got, tc.want)
		}
	}
	for _, side := range []chess.Color{chess.White, chess.Black} {
		played.Score = engine.Score{Kind: "mate", Value: relative(side, engine.Score{Value: -1})}
		if got := grade(side, []Candidate{best, played}, played.UCI, opts).Class; got != Blunder {
			t.Errorf("%v allowed mate in one: %s", side, got)
		}
		mate := best
		mate.Score = engine.Score{Kind: "mate", Value: relative(side, engine.Score{Value: 2})}
		played.Score = engine.Score{Kind: "cp"}
		previous := ExpectedPoints{Loss: .10}
		if got := gradeWithPrior(side, []Candidate{mate, played}, played.UCI, opts, &previous).Class; got != MissedOpportunity {
			t.Errorf("%v missed mate in two: %s", side, got)
		}
		if got := grade(side, []Candidate{mate, played}, played.UCI, opts).Class; got != Blunder {
			t.Errorf("%v gave up mate without a qualifying prior ply: %s", side, got)
		}
	}
}

func TestInitialBookMovesAndNoReentry(t *testing.T) {
	pos := chess.StartingPosition()
	d := Detector{options: DefaultOptions()}
	for _, uci := range []string{"e2e4", "d2d4", "c2c4"} {
		review := Review{Class: Good, Played: &Candidate{UCI: uci}, WinChance: &ExpectedPoints{Loss: .03}}
		d.applyOpening(t.Context(), pos, &review)
		if review.Class != Book {
			t.Errorf("%s: got %s", uci, review.Class)
		}
		review.Class = Brilliant
		d.applyOpening(t.Context(), pos, &review)
		if review.Class != Brilliant {
			t.Errorf("%s: Book masked the verified Brilliant grade", uci)
		}
		review.Class = Good
		d.applyOpening(context.WithValue(t.Context(), bookEligibilityKey{}, false), pos, &review)
		if review.Class != Good {
			t.Errorf("%s: reentered book", uci)
		}
	}
}

func TestOpeningPrefixStaysClosedAfterTransposingBack(t *testing.T) {
	load, err := chess.PGN(strings.NewReader("1. Nh3 Nh6 2. Ng1 Ng8 3. e4 1/2-1/2"))
	if err != nil {
		t.Fatal(err)
	}
	game := chess.NewGame(load)
	positions, moves := game.Positions(), game.Moves()
	if lookupOpening(positions[4], "e2e4") == nil || bookPrefix(positions, moves[:4]) {
		t.Fatal("an opening departure followed by a return to the starting board reentered book")
	}
}

func TestGreatFlipBoundaries(t *testing.T) {
	for _, tc := range []struct {
		before, after float64
		want          bool
	}{
		{.399, .50, true}, {.40, .50, false}, {.39, .499, false},
		{.549, .70, true}, {.55, .70, false}, {.54, .699, false},
	} {
		if got := greatFlip(tc.before, tc.after); got != tc.want {
			t.Errorf("before %v after %v: got %v, want %v", tc.before, tc.after, got, tc.want)
		}
	}
}

func TestGreatFlipChecksChildFromOriginalMoversPerspective(t *testing.T) {
	start := chess.StartingPosition()
	opening, _ := legalMove(start, "e2e4")
	root := start.Update(&opening)
	opts := DefaultOptions()
	analyzer := analysisFunc(func(_ context.Context, req engine.Search) (engine.Analysis, error) {
		reply, _ := legalMove(root, "e7e5")
		if req.FEN != root.Update(&reply).String() || req.Lines != 1 {
			t.Fatalf("unexpected verification search: %+v", req)
		}
		return engine.Analysis{Lines: []engine.Line{
			{Rank: 1, Depth: req.Depth, Score: engine.Score{Kind: "cp", Value: -250}, Moves: []string{"g1f3"}},
		}}, nil
	})
	d, err := NewDetector(analyzer, opts)
	if err != nil {
		t.Fatal(err)
	}
	probe := Candidate{Depth: 14, Score: engine.Score{Kind: "cp", Value: 200}}
	played := Candidate{UCI: "e7e5", Depth: 20, Score: engine.Score{Kind: "cp", Value: -250}}
	points := winComparison(chess.Black, played, played)
	review := Review{Class: Best, Played: &played, WinChance: &points, GradingModel: WinPercentModel}
	if err := d.verifyGreatFlip(t.Context(), root, probe, &review); err != nil || review.Class != Great {
		t.Fatalf("verified Black continuation: %+v, %v", review, err)
	}
}
