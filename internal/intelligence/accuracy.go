package intelligence

import (
	"math"

	"github.com/corentings/chess/v2"
)

func moveAccuracy(lossPP float64) float64 {
	return max(0, min(100, 103.1668*math.Exp(-.04354*lossPP)-3.1669))
}

type SideAccuracy struct {
	Percent float64 `json:"percent"`
	Moves   int     `json:"moves"`
}

type GameAccuracy struct {
	White *SideAccuracy `json:"white,omitempty"`
	Black *SideAccuracy `json:"black,omitempty"`
}

// Aggregate same-root move accuracy using the Lichess window size and equal
// blend of volatility-weighted and harmonic means. Weight windows use the
// first root and then each played position on a consistent White scale.
func aggregateAccuracy(moves []Review, positions []*chess.Position) *GameAccuracy {
	win := make([]*float64, len(moves)+1)
	if first := moves[0].WinChance; first != nil {
		value := first.Best * 100
		if positions[0].Turn() == chess.Black {
			value = 100 - value
		}
		win[0] = &value
	}
	for i, move := range moves {
		if move.Accuracy != nil && move.Confidence != "provisional" {
			value := 100 * winFraction(chess.White, move.Played.Score)
			win[i+1] = &value
		}
	}
	type totals struct {
		weighted, weight, reciprocal float64
		moves                        int
		hasZero                      bool
	}
	var white, black totals
	window := min(len(win), max(2, min(8, len(moves)/10)))
	for i, move := range moves {
		if move.Accuracy == nil || move.Confidence == "provisional" {
			continue
		}
		start := min(len(win)-window, max(0, i-window+2))
		weight := accuracyWeight(win[start : start+window])
		side := &white
		if positions[i].Turn() == chess.Black {
			side = &black
		}
		accuracy := *move.Accuracy
		side.moves++
		side.weighted += accuracy * weight
		side.weight += weight
		if accuracy > 0 {
			side.reciprocal += 1 / accuracy
		} else {
			side.hasZero = true
		}
	}
	combine := func(value totals) *SideAccuracy {
		if value.moves == 0 {
			return nil
		}
		harmonic := 0.0
		if !value.hasZero {
			harmonic = float64(value.moves) / value.reciprocal
		}
		return &SideAccuracy{Percent: (value.weighted/value.weight + harmonic) / 2, Moves: value.moves}
	}
	if white.moves+black.moves == 0 {
		return nil
	}
	return &GameAccuracy{White: combine(white), Black: combine(black)}
}

func accuracyWeight(window []*float64) float64 {
	var sum, squares, count float64
	for _, value := range window {
		if value != nil {
			sum += *value
			squares += *value * *value
			count++
		}
	}
	if count < 2 {
		return .5
	}
	mean := sum / count
	return max(.5, min(12, math.Sqrt(max(0, squares/count-mean*mean))))
}
