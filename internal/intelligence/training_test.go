package intelligence

import (
	"context"
	"errors"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestTrainingRejectsIncompleteRoots(t *testing.T) {
	for _, mode := range []string{"missing", "duplicate", "lost mate"} {
		analyzer := analysisFunc(func(_ context.Context, req engine.Search) (engine.Analysis, error) {
			first := engine.Line{Rank: 1, Depth: req.Depth, Score: engine.Score{Kind: "cp", Value: 30}, Moves: []string{"e2e4"}}
			if req.Lines == 1 {
				if mode == "lost mate" {
					first.Score = engine.Score{Kind: "mate", Value: 4}
				}
				return engine.Analysis{Lines: []engine.Line{first}}, nil
			}
			second := engine.Line{Rank: 2, Depth: req.Depth, Score: engine.Score{Kind: "cp", Value: 29}, Moves: []string{"d2d4"}}
			if mode == "missing" {
				second.Score = engine.Score{}
			}
			if mode == "duplicate" {
				second.Moves = first.Moves
			}
			return engine.Analysis{Lines: []engine.Line{first, second}}, nil
		})
		d, err := NewDetector(analyzer, DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}
		ok, err := d.VerifyTrainingAlternative(t.Context(), chess.StartingPosition(), "d2d4", "e2e4")
		if ok || !errors.Is(err, engine.ErrIncompleteSearch) {
			t.Fatalf("%s should leave the attempt ungraded: %v %v", mode, ok, err)
		}
	}
}

func TestTrainingTablebaseOutcomes(t *testing.T) {
	for _, turn := range []chess.Color{chess.White, chess.Black} {
		sign := relative(turn, engine.Score{Value: 1})
		best := engine.Score{Kind: "cp", Value: sign * 19999, Tablebase: true}
		other := engine.Score{Kind: "cp", Value: sign * 19800, Tablebase: true}
		if !acceptableTrainingScore(turn, other, best) || acceptableTrainingScore(turn, engine.Score{Kind: "draw"}, best) {
			t.Fatalf("%v tablebase distance confused with centipawns", turn)
		}
	}
}

func TestAcceptableTrainingScore(t *testing.T) {
	for _, test := range []struct {
		name             string
		turn             chess.Color
		kind, bestKind   string
		value, bestValue int
		want             bool
	}{
		{"white near best", chess.White, "cp", "cp", 55, 100, true},
		{"black near best", chess.Black, "cp", "cp", -55, -100, true},
		{"outside budget", chess.White, "cp", "cp", 54, 100, false},
		{"loses clear advantage", chess.Black, "cp", "cp", -149, -160, false},
		{"loses stability", chess.White, "cp", "cp", -81, -78, false},
		{"retains mate", chess.Black, "mate", "mate", -3, -1, true},
		{"gives up mate", chess.Black, "cp", "mate", -700, -1, false},
		{"allows mate", chess.White, "mate", "cp", -12, -900, false},
		{"shortens losing mate", chess.White, "mate", "mate", -3, -4, false},
		{"stalemate discards a white win", chess.White, "draw", "cp", 0, 500, false},
		{"stalemate discards a black win", chess.Black, "draw", "cp", 0, -500, false},
		{"draw matches equal evaluation", chess.Black, "draw", "cp", 0, 0, true},
		{"draw saves a loss", chess.White, "draw", "mate", 0, -2, true},
		{"loss instead of draw", chess.Black, "cp", "draw", 500, 0, false},
		{"missing answer", chess.White, "", "cp", 0, 100, false},
		{"missing reference", chess.Black, "cp", "", 50, 0, false},
		{"mate zero has no direction", chess.White, "mate", "cp", 0, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			answer := engine.Score{Kind: test.kind, Value: test.value}
			best := engine.Score{Kind: test.bestKind, Value: test.bestValue}
			if got := acceptableTrainingScore(test.turn, answer, best); got != test.want {
				t.Errorf("accepted = %t, want %t", got, test.want)
			}
		})
	}
}
