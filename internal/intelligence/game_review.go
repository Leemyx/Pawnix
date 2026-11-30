package intelligence

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

type GameReview struct {
	Moves       []Review `json:"moves"`
	Precision   *float64 `json:"precision"`
	ScoredPlies int      `json:"scoredPlies"`
}

func (d *Detector) ReviewGame(ctx context.Context, pgn string, progress func(int, int)) (GameReview, error) {
	if len(pgn) > storage.MaxPGNBytes {
		return GameReview{}, errors.New("PGN is too large")
	}
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return GameReview{}, err
	}
	game := chess.NewGame(load)
	moves, positions := game.Moves(), game.Positions()
	switch game.Outcome() {
	case chess.WhiteWon, chess.BlackWon, chess.Draw:
	default:
		return GameReview{}, errors.New("review requires a completed game")
	}
	if len(moves) == 0 || len(moves) > 2048 {
		return GameReview{}, errors.New("review requires between 1 and 2048 half-moves")
	}
	result := GameReview{Moves: make([]Review, 0, len(moves))}
	if progress != nil {
		progress(0, len(moves))
	}
	var quality float64
	for i, move := range moves {
		if err := ctx.Err(); err != nil {
			return GameReview{}, err
		}
		pos := positions[i]
		review, err := d.review(ctx, pos, uci.Encode(pos, move))
		if err != nil {
			return GameReview{}, fmt.Errorf("half-move %d: %w", i+1, err)
		}
		if review.Played == nil || review.Best == nil {
			return GameReview{}, fmt.Errorf("half-move %d: missing Stockfish evidence", i+1)
		}
		if review.LossCP != nil {
			quality += 100 * math.Exp(-float64(*review.LossCP)/150)
			result.ScoredPlies++
		}
		result.Moves = append(result.Moves, review)
		if progress != nil {
			progress(i+1, len(moves))
		}
	}
	if result.ScoredPlies > 0 {
		precision := quality / float64(result.ScoredPlies)
		result.Precision = &precision
	}
	return result, ctx.Err()
}
