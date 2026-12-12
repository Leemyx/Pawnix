package intelligence

import (
	"math"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

const ClassificationVersion = "win-percent-v7"

const (
	WinPercentModel   = "win-percent"
	StockfishWDLModel = "stockfish-wdl"
)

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
	if score.Kind == "draw" || (score.Tablebase && value == 0) {
		return .5, false
	}
	if score.Kind == "mate" || score.Tablebase {
		if value > 0 {
			return 1, false
		}
		return 0, false
	}
	if score.WDL != nil {
		win := score.WDL.Win
		if color == chess.Black {
			win = score.WDL.Loss
		}
		return float64(2*win+score.WDL.Draw) / 2000, false
	}
	return winFraction(color, score), true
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
	loss := math.Round(max(0, a-b)*1e9) / 1e9
	if best.UCI != "" && best.UCI == played.UCI {
		loss = 0
	}
	return ExpectedPoints{Best: a, Played: b, Loss: loss, Approximate: approxA || approxB}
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
	floor := winFraction(chess.White, engine.Score{Kind: "cp", Value: defensibleFloorCP})
	return points.Best >= .85 && points.Played >= floor && points.Played <= .60 && points.Loss >= .20
}

// normalizeToMover converts a White-relative engine score to a bounded
// centipawn scale from the mover's perspective.
func normalizeToMover(color chess.Color, score engine.Score) int {
	value := relative(color, score)
	if score.Kind == "draw" {
		return 0
	}
	if score.Kind == "mate" {
		distance := min(999, max(value, -value))
		if value < 0 {
			return -10000 + distance*10
		}
		return 10000 - distance*10
	}
	return max(-10000, min(10000, value))
}

func winProb(cp int) float64 {
	return 1 / (1 + math.Exp(-.00368208*float64(cp)))
}

// Win% is stored as a fraction. Multiply by 100 for percentage points.
func winFraction(color chess.Color, score engine.Score) float64 {
	value := relative(color, score)
	switch {
	case score.Kind == "draw" || (score.Tablebase && value == 0):
		return .5
	case score.Tablebase:
		if value > 0 {
			return 1
		}
		return 0
	default:
		return winProb(normalizeToMover(color, score))
	}
}

func winComparison(color chess.Color, best, played Candidate) ExpectedPoints {
	a, b := winFraction(color, best.Score), winFraction(color, played.Score)
	loss := max(0, a-b)
	if best.UCI != "" && best.UCI == played.UCI {
		loss = 0
	}
	return ExpectedPoints{Best: a, Played: b, Loss: loss}
}

func (o Options) comparison(color chess.Color, best, played Candidate) ExpectedPoints {
	if o.GradingModel == StockfishWDLModel {
		return pointComparison(color, best, played)
	}
	return winComparison(color, best, played)
}

func needsGradeVerification(color chess.Color, candidates []Candidate, played string, opts Options) bool {
	move := find(candidates, played)
	if move == nil {
		return false
	}
	first, second := candidates[0], candidates[1]
	if opts.unstableScore(color, first) || opts.unstableScore(color, second) || opts.unstableScore(color, *move) {
		return true
	}
	if played == first.UCI {
		return criticalMove(color, first, second, opts) || retainedWinAfterMate(color, first, second, opts)
	}
	points := opts.comparison(color, first, *move)
	if criticalMove(color, first, second, opts) && points.Loss <= .015 {
		return true
	}
	if first.Score.Kind != move.Score.Kind || first.Score.Tablebase != move.Score.Tablebase || missedWin(points) {
		return true
	}
	t := opts.pointThresholds()
	if points.Loss >= t.Inaccuracy {
		return true
	}
	for _, threshold := range []float64{t.Excellent, t.Good, t.Inaccuracy, t.Mistake} {
		if math.Abs(points.Loss-threshold) <= .006 {
			return true
		}
	}
	return false
}

func criticalMove(color chess.Color, first, second Candidate, opts Options) bool {
	if retainedWinAfterMate(color, first, second, opts) {
		return false
	}
	points := winComparison(color, first, second)
	if opts.GradingModel != StockfishWDLModel {
		return points.Loss >= .12
	}
	return defensiveResource(color, first, second, opts) ||
		(points.Best >= .80 && points.Played < .60 && points.Loss >= .25)
}

type priorMovePointsKey struct{}

func openedWinningOpportunity(previous ExpectedPoints) bool {
	// A loss of ten percentage points qualifies the opponent's previous move.
	return previous.Loss >= .10
}

func (o Options) unstableScore(color chess.Color, candidate Candidate) bool {
	if candidate.priorScore == nil {
		return false
	}
	previous := *candidate.priorScore
	current := candidate.Score
	if previous.Kind != current.Kind || previous.Tablebase != current.Tablebase {
		return true
	}
	forward := o.comparison(color, candidate, Candidate{Score: previous})
	backward := o.comparison(color, Candidate{Score: previous}, candidate)
	return max(forward.Loss, backward.Loss) >= .10
}
