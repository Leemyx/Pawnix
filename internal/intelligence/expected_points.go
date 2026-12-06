package intelligence

import (
	"math"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

const ClassificationVersion = "expected-points-v2"

type ExpectedPointThresholds struct {
	Excellent, Good, Inaccuracy, Mistake float64
}

func DefaultExpectedPointThresholds() ExpectedPointThresholds {
	return ExpectedPointThresholds{Excellent: .02, Good: .05, Inaccuracy: .10, Mistake: .20}
}

func (t ExpectedPointThresholds) Valid() bool {
	return 0 < t.Excellent && t.Excellent < t.Good && t.Good < t.Inaccuracy && t.Inaccuracy < t.Mistake && t.Mistake <= 1
}

func (o Options) pointThresholds() ExpectedPointThresholds {
	if o.Thresholds == (ExpectedPointThresholds{}) {
		return DefaultExpectedPointThresholds()
	}
	return o.Thresholds
}

type ExpectedPoints struct {
	Best, Played, Loss float64
	Approximate        bool
}

func expectedScore(color chess.Color, score engine.Score) (float64, bool) {
	value := relative(color, score)
	if score.Kind == "mate" || score.Tablebase {
		if value > 0 {
			return 1, false
		}
		return 0, false
	}
	if score.Kind == "draw" {
		return .5, false
	}
	if score.WDL != nil {
		win := score.WDL.Win
		if color == chess.Black {
			win = score.WDL.Loss
		}
		return float64(2*win+score.WDL.Draw) / 2000, false
	}
	// Smooth, symmetric fallback on normalized Stockfish centipawns.
	// This is a grading scale, not a calibrated human win probability.
	return .5 + .5*math.Tanh(float64(value)/300), true
}

func pointComparison(color chess.Color, best, played Candidate) ExpectedPoints {
	a, approxA := expectedScore(color, best.Score)
	b, approxB := expectedScore(color, played.Score)
	if approxA != approxB {
		first, second := best.Score, played.Score
		first.WDL, second.WDL = nil, nil
		a, _ = expectedScore(color, first)
		b, _ = expectedScore(color, second)
	}
	return ExpectedPoints{Best: a, Played: b, Loss: math.Round(max(0, a-b)*1e9) / 1e9, Approximate: approxA || approxB}
}

func (t ExpectedPointThresholds) grade(loss float64) Class {
	switch {
	case loss < t.Excellent:
		return Excellent
	case loss < t.Good:
		return Good
	case loss < t.Inaccuracy:
		return Inaccuracy
	case loss < t.Mistake:
		return Mistake
	default:
		return Blunder
	}
}

func missedWin(points ExpectedPoints) bool {
	return points.Best >= .85 && points.Played >= .25 && points.Played <= .60 && points.Loss >= .20
}

func needsGradeVerification(color chess.Color, candidates []Candidate, played string, opts Options) bool {
	move := find(candidates, played)
	if move == nil {
		return false
	}
	first, second := candidates[0], candidates[1]
	if unstableScore(color, first) || unstableScore(color, *move) {
		return true
	}
	if played == first.UCI {
		return criticalMove(color, first, second, opts)
	}
	points := pointComparison(color, first, *move)
	if first.Score.Kind != move.Score.Kind || first.Score.Tablebase != move.Score.Tablebase || missedWin(points) {
		return true
	}
	t := opts.pointThresholds()
	for _, threshold := range []float64{t.Excellent, t.Good, t.Inaccuracy, t.Mistake} {
		if math.Abs(points.Loss-threshold) <= .006 {
			return true
		}
	}
	return false
}

func criticalMove(color chess.Color, first, second Candidate, opts Options) bool {
	points := pointComparison(color, first, second)
	return defensiveResource(color, first, second, opts) ||
		(points.Best >= .80 && points.Played < .60 && points.Loss >= .25)
}

type priorMovePointsKey struct{}

func openedWinningOpportunity(previous ExpectedPoints) bool {
	// Expected points from the previous mover's side must fall far enough
	// to turn an opponent's defensible position into a winning opportunity.
	return previous.Best > .15 && previous.Played <= .15 && previous.Loss >= .10
}

func unstableScore(color chess.Color, candidate Candidate) bool {
	if candidate.priorScore == nil {
		return false
	}
	previous := *candidate.priorScore
	current := candidate.Score
	if previous.Kind != current.Kind || previous.Tablebase != current.Tablebase {
		return true
	}
	forward := pointComparison(color, candidate, Candidate{Score: previous})
	backward := pointComparison(color, Candidate{Score: previous}, candidate)
	return max(forward.Loss, backward.Loss) >= .10
}
