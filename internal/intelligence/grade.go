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
	winning := d.options.WinningCP
	if candidate.Score.Kind == "mate" && relative(color, candidate.Score) > 0 {
		winning *= 2
	}
	for _, alternative := range candidates {
		if alternative.UCI != candidate.UCI && defensible(color, alternative, winning) {
			return false
		}
	}
	return true
}

func grade(color chess.Color, candidates []Candidate, played string, opts Options) Review {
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
	if best.Score.Kind == "cp" && move.Score.Kind == "cp" {
		loss := max(0, relative(color, best.Score)-relative(color, move.Score))
		r.LossCP = &loss
	}
	points := pointComparison(color, best, move)
	r.ExpectedPoints = &points
	equivalent := best.Score.Kind == move.Score.Kind &&
		(best.Score.Value == move.Score.Value || (r.LossCP != nil && *r.LossCP <= 5 && points.Loss <= .005))
	switch {
	case played == best.UCI:
		r.Class = Best
		if len(candidates) > 1 && best.Depth >= max(opts.ProbeDepth+1, opts.VerifyDepth-2) &&
			criticalMove(color, best, candidates[1], opts) {
			r.Class = Great
			second := candidates[1]
			r.DefensiveResource = defensiveResource(color, best, second, opts)
			comparison := pointComparison(color, best, second)
			r.Evidence = []string{fmt.Sprintf("The next candidate, %s, falls from %.3f to %.3f expected points in the deeper search.", second.SAN, comparison.Best, comparison.Played)}
		}
	case equivalent:
		r.Class = Best
	case move.Score.Kind == "mate" && relative(color, move.Score) < 0 &&
		(best.Score.Kind != "mate" || relative(color, best.Score) > 0):
		r.Class = Blunder
	case missedWin(points) && best.Depth >= max(opts.ProbeDepth+1, opts.VerifyDepth-2):
		r.Class = MissedOpportunity
	default:
		r.Class = opts.pointThresholds().grade(points.Loss)
	}
	return r
}
