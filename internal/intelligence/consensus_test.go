package intelligence

import (
	"context"
	"errors"
	"slices"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

type analysisFunc func(context.Context, engine.Search) (engine.Analysis, error)

func (f analysisFunc) Analyze(ctx context.Context, s engine.Search) (engine.Analysis, error) {
	return f(ctx, s)
}

func TestConsensusChecksDisagreementAndDeduplicates(t *testing.T) {
	stockfish := analysisFunc(func(_ context.Context, s engine.Search) (engine.Analysis, error) {
		moves := s.RootMoves
		if len(moves) == 0 {
			moves = []string{"e2e4", "d2d4", "g1f3"}
		}
		ordered := []string{"e2e4", "d2d4", "g1f3", "f2f3"}
		out := engine.Analysis{}
		for i, move := range ordered {
			if !slices.Contains(moves, move) {
				continue
			}
			out.Lines = append(out.Lines, engine.Line{Rank: len(out.Lines) + 1, Depth: s.Depth, Score: engine.Score{Kind: "cp", Value: 20 - i*15}, Moves: []string{move}})
			if move == "f2f3" {
				out.Lines[len(out.Lines)-1].Score.Value = -220
			}
		}
		return out, nil
	})
	d, err := NewDetector(stockfish, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	suggest := func(moves ...string) analysisFunc {
		return func(_ context.Context, _ engine.Search) (engine.Analysis, error) {
			out := engine.Analysis{}
			for _, move := range moves {
				out.Lines = append(out.Lines, engine.Line{Moves: []string{move}, Score: engine.Score{Kind: "cp", Value: 9999}})
			}
			return out, nil
		}
	}
	bad := analysisFunc(func(context.Context, engine.Search) (engine.Analysis, error) {
		return engine.Analysis{}, errors.New("missing")
	})
	result, err := d.Compare(t.Context(), chess.StartingPosition().String(), StyleProfile{Style: StyleHumanLike, LossBudgetCP: 50},
		[]Source{{"Patricia", suggest("f2f3", "d2d4")}, {"Maia", suggest("d2d4", "e2e5")}, {"Lc0", bad}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Moves) != 3 || result.Moves[0].UCI != "d2d4" || len(result.Moves[0].Sources) != 3 ||
		result.Moves[0].Score.Value != 5 || !result.Moves[0].Verified || !slices.Contains(result.Unavailable, "Lc0") {
		t.Fatalf("unexpected comparison %+v", result)
	}
}

func TestCustomWeights(t *testing.T) {
	p := StyleProfile{Style: StyleCustom, LossBudgetCP: 20}
	if p.Validate() == nil {
		t.Fatal("accepted zero weights")
	}
	p.Weights.Defense, p.Weights.Objective = 3, 1
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := recommendationScore(p, StyleScores{Defense: 80, Objective: 40}, StyleEvidence{}); got != 70 {
		t.Fatalf("score %d", got)
	}
}
