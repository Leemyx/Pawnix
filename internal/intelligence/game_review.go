package intelligence

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"chessnexus/internal/engine"
	"chessnexus/internal/gamepgn"
	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

type GameReview struct {
	Moves       []Review                `json:"moves"`
	Precision   *float64                `json:"precision"`
	Opening     *Opening                `json:"opening"`
	Accuracy    *GameAccuracy           `json:"accuracy,omitempty"`
	ScoredPlies int                     `json:"scoredPlies"`
	Source      *GameReviewSource       `json:"source,omitempty"`
	Metrics     []storage.ReviewMetrics `json:"-"`
}

type GameReviewSource struct {
	Engine  string        `json:"engine"`
	Config  engine.Config `json:"config"`
	Options Options       `json:"options"`
	SavedAt string        `json:"savedAt"`
}

func (d *Detector) ReviewGame(ctx context.Context, pgn string, progress func(int, int)) (GameReview, error) {
	return d.ResumeGameReview(ctx, pgn, nil, nil, progress)
}

func (d *Detector) ResumeGameReview(ctx context.Context, pgn string, saved []Review, checkpoint func(int, Review) error, progress func(int, int)) (GameReview, error) {
	if len(pgn) > storage.MaxPGNBytes {
		return GameReview{}, errors.New("PGN is too large")
	}
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return GameReview{}, err
	}
	game := chess.NewGame(load)
	moves, positions := game.Moves(), game.Positions()
	switch gamepgn.Outcome(game, pgn) {
	case chess.WhiteWon, chess.BlackWon, chess.Draw:
	default:
		return GameReview{}, errors.New("review requires a completed game")
	}
	if len(moves) == 0 || len(moves) > 2048 {
		return GameReview{}, errors.New("review requires between 1 and 2048 half-moves")
	}
	if len(saved) > len(moves) {
		return GameReview{}, errors.New("saved review exceeds the game length")
	}
	result := GameReview{Moves: make([]Review, 0, len(moves))}
	if progress != nil {
		progress(len(saved), len(moves))
	}
	var quality float64
	inBook := true
	metrics := make(map[[2]string]*storage.ReviewMetrics)
	for i, move := range moves {
		if err := ctx.Err(); err != nil {
			return GameReview{}, err
		}
		pos := positions[i]
		played := uci.Encode(pos, move)
		var review Review
		if i < len(saved) {
			review = saved[i]
		} else {
			reviewContext := context.WithValue(withGameHistory(ctx, positions, moves, i), bookEligibilityKey{}, inBook)
			if i > 0 && result.Moves[i-1].Confidence != "provisional" {
				reviewContext = context.WithValue(reviewContext, priorMovePointsKey{}, result.Moves[i-1].WinChance)
			}
			review, err = d.review(reviewContext, pos, played)
			if err != nil {
				return GameReview{}, fmt.Errorf("half-move %d: %w", i+1, err)
			}
		}
		if review.Played == nil || review.Played.UCI != played || (review.Best == nil && review.Class != Forced && review.Class != Unclassified) {
			return GameReview{}, fmt.Errorf("half-move %d: missing Stockfish evidence", i+1)
		}
		review.Classification = strings.ToLower(string(review.Class))
		review.Opening = nil
		if inBook {
			entry := openingAt(positions[i+1])
			inBook = entry != nil
			if entry != nil && entry.Name != "" && (result.Opening == nil || *entry != *result.Opening) {
				result.Opening = entry
				review.Opening = entry
			}
		}
		if i >= len(saved) && checkpoint != nil {
			if err := checkpoint(i, review); err != nil {
				return GameReview{}, fmt.Errorf("saving half-move %d: %w", i+1, err)
			}
		}
		key := [2]string{pos.Turn().String(), profilePhase(pos)}
		row := metrics[key]
		if row == nil {
			row = &storage.ReviewMetrics{Side: key[0], Phase: key[1]}
			metrics[key] = row
		}
		row.Moves++
		if review.Class == Blunder && review.Confidence != "provisional" {
			row.Blunders++
		}
		if review.LossCP != nil {
			points := 100 * math.Exp(-float64(*review.LossCP)/150)
			quality += points
			row.Quality += points
			row.Scored++
			result.ScoredPlies++
		}
		result.Moves = append(result.Moves, review)
		if progress != nil && i >= len(saved) {
			progress(i+1, len(moves))
		}
	}
	for _, row := range metrics {
		result.Metrics = append(result.Metrics, *row)
	}
	if result.ScoredPlies > 0 {
		precision := quality / float64(result.ScoredPlies)
		result.Precision = &precision
	}
	result.Accuracy = aggregateAccuracy(result.Moves, positions)
	return result, ctx.Err()
}
