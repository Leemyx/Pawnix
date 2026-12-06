package intelligence

import (
	"context"
	"math"
	"strings"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestMoveAccuracyFormulaAndGameAggregation(t *testing.T) {
	for _, loss := range []float64{0, 2, 5, 10, 20, 50, 100} {
		want := max(0, min(100, 103.1668*math.Exp(-.04354*loss)-3.1669))
		if got := moveAccuracy(loss); math.Abs(got-want) > 1e-12 {
			t.Fatalf("loss %.1f: accuracy %f, want %f", loss, got, want)
		}
	}
	load, err := chess.PGN(strings.NewReader(foolsMate))
	if err != nil {
		t.Fatal(err)
	}
	positions := chess.NewGame(load).Positions()
	perfect, half, provisional := 100.0, 50.0, 4.0
	accuracy := aggregateAccuracy([]Review{
		{Accuracy: &perfect, WinChance: &ExpectedPoints{Best: .5}, Played: &Candidate{Score: engine.Score{Kind: "cp"}}},
		{Accuracy: &half, Played: &Candidate{Score: engine.Score{Kind: "cp"}}},
		{Accuracy: &half, Played: &Candidate{Score: engine.Score{Kind: "cp", Value: 400}}},
		{Accuracy: &provisional, Confidence: "provisional"},
	}, positions)
	wantWhite := ((100*.5+50*12)/(.5+12) + 2/(1./100+1./50)) / 2
	if math.Abs(accuracy.White.Percent-wantWhite) > 1e-9 || accuracy.White.Moves != 2 ||
		accuracy.Black.Moves != 1 || accuracy.Black.Percent != 50 {
		t.Fatalf("aggregate %+v, White %+v, Black %+v", accuracy, accuracy.White, accuracy.Black)
	}
}

func TestSevereGradesRequireStableDeeperSearch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		probe, deep int
		confidence  string
	}{{"confirmed", -320, -330, "verified"}, {"crosses threshold", -195, -330, "provisional"}} {
		t.Run(tc.name, func(t *testing.T) {
			opts := DefaultOptions()
			deepSearch := false
			detector, err := NewDetector(analysisFunc(func(_ context.Context, request engine.Search) (engine.Analysis, error) {
				played := tc.probe
				if request.Depth == opts.VerifyDepth {
					deepSearch = true
					played = tc.deep
				}
				return engine.Analysis{Lines: []engine.Line{
					{Rank: 1, Depth: request.Depth, Score: engine.Score{Kind: "cp"}, Moves: []string{"e2e4"}},
					{Rank: 2, Depth: request.Depth, Score: engine.Score{Kind: "cp", Value: -20}, Moves: []string{"g1f3"}},
					{Rank: 3, Depth: request.Depth, Score: engine.Score{Kind: "cp", Value: played}, Moves: []string{"d2d4"}},
				}}, nil
			}), opts)
			if err != nil {
				t.Fatal(err)
			}
			review, err := detector.ReviewPosition(t.Context(), chess.StartingPosition().String(), "d2d4")
			if err != nil || !deepSearch || review.Class != Blunder || review.Confidence != tc.confidence {
				t.Fatalf("deep search %v, grade %s, confidence %s, error %v", deepSearch, review.Class, review.Confidence, err)
			}
		})
	}
}
