package intelligence

import (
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
	best := &candidates[0]
	r := Review{Best: best, Played: find(candidates, played)}
	if r.Played == nil {
		return r
	}
	if best.Score.Kind == "cp" && r.Played.Score.Kind == "cp" {
		loss := max(0, relative(color, best.Score)-relative(color, r.Played.Score))
		r.LossCP = &loss
	}
	if played == best.UCI {
		r.Class = Best
		if len(candidates) > 1 && best.Depth >= opts.VerifyDepth-2 &&
			defensiveResource(color, *best, candidates[1], opts) {
			r.Class, r.DefensiveResource = Great, true
		}
		return r
	}
	if r.LossCP == nil {
		r.Class = Excellent
		if materiallyWorse(color, *r.Played, *best, 1) {
			switch {
			case r.Played.Score.Kind == "mate" && relative(color, r.Played.Score) < 0 &&
				(best.Score.Kind != "mate" || relative(color, best.Score) > 0):
				r.Class = Blunder
			case best.Score.Kind == "mate" && relative(color, best.Score) > 0 &&
				r.Played.Score.Kind == "cp" && !defensible(color, *r.Played, defensibleFloorCP):
				r.Class = Blunder
			case best.Score.Kind == "mate" && relative(color, best.Score) > 0 &&
				r.Played.Score.Kind != "mate" && !defensible(color, *r.Played, opts.WinningCP):
				r.Class = MissedOpportunity
			default:
				r.Class = Inaccuracy
			}
		}
		return r
	}
	loss := *r.LossCP
	switch {
	case defensible(color, *best, opts.WinningCP) && defensible(color, *r.Played, defensibleFloorCP) &&
		!defensible(color, *r.Played, 60) && loss >= 150:
		r.Class = MissedOpportunity
	case loss <= 25:
		r.Class = Excellent
	case loss <= 55:
		r.Class = Good
	case loss <= 110:
		r.Class = Inaccuracy
	case loss <= 215 && relative(color, r.Played.Score) >= max(500, opts.WinningCP):
		// A modest loss in a position that remains clearly winning is less serious.
		r.Class = Inaccuracy
	case loss <= 215:
		r.Class = Mistake
	default:
		r.Class = Blunder
	}
	return r
}
