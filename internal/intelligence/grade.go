package intelligence

import (
	"fmt"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

const defensibleFloorCP = -160

func relative(color chess.Color, score engine.Score) int {
	if color == chess.Black {
		return -score.Value
	}
	return score.Value
}

func materiallyWorse(color chess.Color, move, reference Candidate, cp int) bool {
	got, want := relative(color, move.Score), relative(color, reference.Score)
	switch {
	case reference.Score.Kind == "mate" && want > 0:
		return move.Score.Kind != "mate" || got < 0 || got > want
	case move.Score.Kind == "mate" && got < 0:
		return reference.Score.Kind != "mate" || want > 0 || got > want
	case move.Score.Kind == "cp" && reference.Score.Kind == "cp":
		return want-got >= cp
	}
	return false
}

func defensible(color chess.Color, candidate Candidate, threshold int) bool {
	score := relative(color, candidate.Score)
	if candidate.Score.Kind == "mate" {
		return score > 0
	}
	return score >= threshold
}

func defensiveResource(color chess.Color, first, second Candidate, opts Options) bool {
	return defensible(color, first, opts.MinSoundCP) && !defensible(color, second, defensibleFloorCP) &&
		materiallyWorse(color, second, first, 140)
}

func (d *Detector) competitive(color chess.Color, candidates []Candidate, candidate *Candidate) bool {
	if !defensible(color, *candidate, d.options.MinSoundCP) ||
		materiallyWorse(color, *candidate, candidates[0], d.options.NearBestCP+1) {
		return false
	}
	return d.decisiveAlternative(color, candidates, candidate) == nil
}

func (d *Detector) decisiveAlternative(color chess.Color, candidates []Candidate, candidate *Candidate) *Candidate {
	winning := d.options.WinningCP
	if candidate.Score.Kind == "mate" && relative(color, candidate.Score) > 0 {
		winning *= 2
	}
	for _, alternative := range candidates {
		if alternative.UCI != candidate.UCI && defensible(color, alternative, winning) {
			return &alternative
		}
	}
	return nil
}

func grade(color chess.Color, candidates []Candidate, played string, opts Options) Review {
	return gradeWithPrior(color, candidates, played, opts, nil)
}

// A mate score saturates Win%. Only override that comparison when the
// alternative has independent outcome evidence, never a cp-derived estimate.
func retainedWinAfterMate(color chess.Color, best, move Candidate, opts Options) bool {
	if best.Score.Kind != "mate" || relative(color, best.Score) <= 0 ||
		move.Score.Kind != "cp" || best.Depth != move.Depth {
		return false
	}
	if move.Score.Tablebase {
		return relative(color, move.Score) > 0
	}
	score, approximate := expectedScore(color, move.Score)
	return !approximate && relative(color, move.Score) >= opts.WinningCP && score >= .85
}

func gradeWithPrior(color chess.Color, candidates []Candidate, played string, opts Options, previous *ExpectedPoints) Review {
	r := Review{AlgorithmVersion: ClassificationVersion}
	if played != "" {
		r.Class = Unclassified
	}
	if len(candidates) == 0 {
		return r
	}
	r.Best, r.Played = &candidates[0], find(candidates, played)
	if r.Played == nil {
		return r
	}
	best, move := *r.Best, *r.Played
	if best.Score.Kind == "" || move.Score.Kind == "" || best.Depth != move.Depth || best.Depth < 4 {
		return r
	}
	if best.Score.Kind == "cp" && move.Score.Kind == "cp" && !best.Score.Tablebase && !move.Score.Tablebase {
		loss := max(0, relative(color, best.Score)-relative(color, move.Score))
		r.LossCP = &loss
	}
	points := pointComparison(color, best, move)
	r.ExpectedPoints = &points
	chance := winComparison(color, best, move)
	r.WinChance = &chance
	accuracy := moveAccuracy(chance.Loss * 100)
	r.Accuracy = &accuracy
	r.GradingModel = WinPercentModel
	if opts.GradingModel == StockfishWDLModel {
		r.GradingModel = StockfishWDLModel
	}
	if retainedWinAfterMate(color, best, move, opts) {
		r.MissedMate = relative(color, best.Score)
		r.Class = opts.pointThresholds().grade(points.Loss)
		r.Evidence = []string{r.MateLesson()}
		return r
	}
	if r.GradingModel == WinPercentModel {
		r.Class = winPercentGrade(color, candidates, move, chance, opts, previous)
		if r.Class == Great {
			r.DefensiveResource = defensiveResource(color, best, candidates[1], opts)
			r.Evidence = []string{fmt.Sprintf("The next candidate, %s, loses at least 12 percentage points on the Win%% scale.", candidates[1].SAN)}
		}
		return r
	}
	grading := opts.comparison(color, best, move)
	equivalent := best.Score.Kind == move.Score.Kind && best.Score.Tablebase == move.Score.Tablebase &&
		((best.Score.Value == move.Score.Value && grading.Loss <= .005) ||
			(r.LossCP != nil && *r.LossCP <= 5 && grading.Loss <= .005))
	ordinary := opts.pointThresholds().grade(grading.Loss)
	switch {
	case played == best.UCI:
		r.Class = Best
		if len(candidates) > 1 && best.Depth >= max(opts.ProbeDepth+1, opts.VerifyDepth-2) &&
			criticalMove(color, best, candidates[1], opts) {
			r.Class = Great
			second := candidates[1]
			r.DefensiveResource = defensiveResource(color, best, second, opts)
			comparison := winComparison(color, best, second)
			r.Evidence = []string{fmt.Sprintf("The next candidate, %s, falls from %.1f%% to %.1f%% on the Win%% scale in the deeper search.", second.SAN, 100*comparison.Best, 100*comparison.Played)}
		}
	case equivalent:
		r.Class = Best
	case move.Score.Kind == "mate" && relative(color, move.Score) < 0 &&
		(best.Score.Kind != "mate" || relative(color, best.Score) > 0):
		r.Class = Blunder
	case missedWin(chance) && (ordinary == Mistake || ordinary == Blunder) &&
		best.Depth >= max(opts.ProbeDepth+1, opts.VerifyDepth-2):
		r.Class = MissedOpportunity
	default:
		r.Class = ordinary
	}
	return r
}

// winPercentGrade applies the ordered Win% rules to comparable root lines.
// Explicit mate transitions take precedence over the ordinary loss bands.
func winPercentGrade(color chess.Color, candidates []Candidate, played Candidate, points ExpectedPoints, opts Options, previous *ExpectedPoints) Class {
	best := candidates[0]
	verified := best.Depth >= max(opts.ProbeDepth+1, opts.VerifyDepth-2)
	bestMate := best.Score.Kind == "mate" && relative(color, best.Score) > 0
	playedMate := played.Score.Kind == "mate" && relative(color, played.Score) > 0
	allowsMate := played.Score.Kind == "mate" && relative(color, played.Score) < 0 &&
		(best.Score.Kind != "mate" || bestMate)
	givesUpMate := bestMate && !playedMate && points.Played < .85
	missed := previous != nil && openedWinningOpportunity(*previous) &&
		points.Loss > .10 && points.Best >= .65 && points.Played <= .55
	thresholds := opts.pointThresholds()
	switch {
	case allowsMate:
		return Blunder
	case givesUpMate && missed && verified:
		return MissedOpportunity
	case givesUpMate:
		return Blunder
	case verified && len(candidates) > 1 && points.Loss <= .015 && criticalMove(color, best, candidates[1], opts):
		return Great
	case played.UCI == best.UCI || points.Loss <= .005:
		return Best
	case points.Loss <= thresholds.Excellent:
		return Excellent
	case points.Loss <= thresholds.Good:
		return Good
	case points.Loss <= thresholds.Inaccuracy:
		return Inaccuracy
	case points.Loss <= thresholds.Mistake:
		return Mistake
	case missed && verified:
		return MissedOpportunity
	default:
		return Blunder
	}
}
