package intelligence

import (
	"context"
	"errors"
	"strings"

	"github.com/corentings/chess/v2"
)

type TrainingExercise struct {
	ID       int64    `json:"id"`
	Ply      int      `json:"ply"`
	FEN      string   `json:"fen"`
	Played   string   `json:"played"`
	Solution string   `json:"solution"`
	SAN      string   `json:"san"`
	Class    Class    `json:"class"`
	Style    Style    `json:"style"`
	Line     []string `json:"line"`
}

func (d *Detector) ExerciseFromGame(ctx context.Context, pgn, side string, style Style, skip map[int]bool) (*TrainingExercise, error) {
	switch style {
	case StyleBest, StyleAggressive, StyleDefensive, StyleTactical, StyleBrilliant:
	default:
		return nil, errors.New("unsupported training style")
	}
	if side != "w" && side != "b" {
		return nil, errors.New("choose White or Black")
	}
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return nil, err
	}
	game := chess.NewGame(load)
	if game.Outcome() == chess.NoOutcome {
		return nil, errors.New("training requires a completed game")
	}
	moves, positions := game.Moves(), game.Positions()
	checked := 0
	for ply := len(moves) - 1; ply >= 0 && checked < 8; ply-- {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		pos := positions[ply]
		if pos.Turn().String() != side || skip[ply] || len(pos.ValidMovesUnsafe()) < 2 {
			continue
		}
		checked++
		move := uci.Encode(pos, moves[ply])
		review, err := d.review(ctx, pos, move)
		if err != nil {
			return nil, err
		}
		solution := review.Best
		if review.Class == MissedBrilliance {
			solution = review.Exceptional
		}
		if solution == nil || review.Played == nil || solution.UCI == move ||
			!materiallyWorse(pos.Turn(), *review.Played, *solution, 100) {
			continue
		}
		evidence := d.styleEvidence(pos, *solution)
		answer, _ := legalMove(pos, solution.UCI)
		tactical, _ := tacticalEvidence(pos, answer, pos.Update(&answer), evidence)
		switch style {
		case StyleBrilliant:
			if review.Class != MissedBrilliance {
				continue
			}
		case StyleAggressive:
			if styleScore(StyleAggressive, evidence) < 35 {
				continue
			}
		case StyleDefensive:
			if !defensible(pos.Turn(), *solution, -60) || defensible(pos.Turn(), *review.Played, -155) {
				continue
			}
		case StyleTactical:
			if tactical < 24 && solution.Score.Kind != "mate" {
				continue
			}
		}
		return &TrainingExercise{Ply: ply, FEN: pos.String(), Played: review.Played.SAN, Solution: solution.UCI,
			SAN: solution.SAN, Class: review.Class, Style: style, Line: solution.Variation}, nil
	}
	return nil, nil
}
