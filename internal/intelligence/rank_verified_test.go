package intelligence

import (
	"chessnexus/internal/engine"
	"testing"
)

func TestRankVerifiedAutomaticAndQuality(t *testing.T) {
	const fen = "7k/8/8/8/8/8/4r3/4K3 w - - 0 1"
	lines := []engine.Line{
		{Rank: 1, Depth: 18, Score: engine.Score{Kind: "cp", Value: 0}, Moves: []string{"e1e2"}},
		{Rank: 2, Depth: 18, Score: engine.Score{Kind: "cp", Value: -400}, Moves: []string{"e1d1"}},
	}
	chosen, ranked, err := RankVerified(fen, "Automatic", lines)
	if err != nil || chosen != "Defensive" || len(ranked) != 1 || ranked[0].Moves[0] != "e1e2" {
		t.Fatalf("style %q candidates %+v error %v", chosen, ranked, err)
	}
	if len(lines) != 2 || lines[1].Rank != 2 {
		t.Fatal("mutated verified snapshot")
	}
	chosen, ranked, err = RankVerified(fen, "Best", lines)
	if err != nil || chosen != "Best" || len(ranked) != 2 {
		t.Fatalf("manual override %s %+v %v", chosen, ranked, err)
	}
}
