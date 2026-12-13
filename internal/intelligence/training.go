package intelligence

import (
	"context"
	"errors"
	"slices"
	"strings"

	"chessnexus/internal/engine"
	"chessnexus/internal/gamepgn"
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
	Evidence []string `json:"evidence"`
}

func (d *Detector) ExerciseFromGame(ctx context.Context, pgn, side string, style Style, skip map[int]bool, minLossCP int) (*TrainingExercise, error) {
	switch style {
	case StyleBest, StyleAggressive, StyleDefensive, StyleTactical, StyleBrilliant, Style("Opening"), StyleEndgame:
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
	if gamepgn.Outcome(game, pgn) == chess.NoOutcome {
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
		if (style == Style("Opening") && profilePhase(pos) != "opening") ||
			(style == StyleEndgame && profilePhase(pos) != "endgame") {
			continue
		}
		checked++
		move := uci.Encode(pos, moves[ply])
		review, err := d.review(withGameHistory(ctx, game.Positions(), moves, ply), pos, move)
		if err != nil {
			return nil, err
		}
		if !review.Stable() || review.MissedMate > 0 {
			continue
		}
		solution := review.Best
		if review.MissedSacrifice {
			solution = review.Exceptional
		}
		if solution == nil || review.Played == nil || solution.UCI == move ||
			!materiallyWorse(pos.Turn(), *review.Played, *solution, minLossCP) {
			continue
		}
		evidence := d.styleEvidence(pos, *solution)
		answer, _ := legalMove(pos, solution.UCI)
		tactical, _ := tacticalEvidence(pos, answer, pos.Update(&answer), evidence)
		switch style {
		case StyleBrilliant:
			if !review.MissedSacrifice {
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
		return newTrainingExercise(pos, ply, style, review, solution), nil
	}
	return nil, nil
}

// ExerciseAtPly verifies one decision from a completed game.
func (d *Detector) ExerciseAtPly(ctx context.Context, pgn string, ply int) (*TrainingExercise, string, error) {
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return nil, "", err
	}
	game := chess.NewGame(load)
	if gamepgn.Outcome(game, pgn) == chess.NoOutcome {
		return nil, "", errors.New("training requires a completed game")
	}
	moves := game.Moves()
	if ply < 0 || ply >= len(moves) {
		return nil, "", errors.New("select a move from the game")
	}
	pos := game.Positions()[ply]
	move := uci.Encode(pos, moves[ply])
	review, err := d.review(withGameHistory(ctx, game.Positions(), moves, ply), pos, move)
	if err != nil {
		return nil, "", err
	}
	if !review.Stable() {
		return nil, "", errors.New("the evaluation is still provisional. Reanalyze before saving this exercise")
	}
	solution := review.Best
	switch review.Class {
	case MissedBrilliance:
		solution = review.Exceptional
	case Blunder, Mistake, MissedOpportunity:
	default:
		return nil, "", errors.New("Stockfish did not confirm a mistake or missed opportunity on this move")
	}
	if solution == nil || review.Played == nil || solution.UCI == move || len(solution.Variation) == 0 {
		return nil, "", errors.New("Stockfish did not verify an alternative move for practice")
	}
	return newTrainingExercise(pos, ply, StyleBest, review, solution), pos.Turn().String(), nil
}

func newTrainingExercise(pos *chess.Position, ply int, style Style, review Review, solution *Candidate) *TrainingExercise {
	fen := pos.String()
	return &TrainingExercise{Ply: ply, FEN: fen, Played: review.Played.SAN, Solution: solution.UCI,
		SAN: solution.SAN, Class: review.Class, Style: style, Line: solution.Variation,
		Evidence: append(PlanEvidence(fen, solution.UCI), review.PlayedEvidence(fen)...)}
}

// VerifyTrainingAlternative compares legal roots at a common Stockfish depth.
func (d *Detector) VerifyTrainingAlternative(ctx context.Context, pos *chess.Position, move, solution string) (bool, error) {
	best, err := d.search(ctx, pos, nil, 1, true)
	if err != nil {
		return false, err
	}
	if len(best) == 0 || !validTrainingScore(best[0].Score) {
		return false, engine.ErrIncompleteSearch
	}
	roots := []string{move}
	for _, root := range []string{best[0].UCI, solution} {
		if slices.Contains(roots, root) {
			continue
		}
		roots = append(roots, root)
	}
	lines, err := d.search(ctx, pos, roots, len(roots), true)
	if err != nil {
		return false, err
	}
	if len(lines) == 0 || lines[0].Depth < d.options.ProbeDepth {
		return false, errors.New("Stockfish reached insufficient depth to grade the alternative")
	}
	answer := find(lines, move)
	if answer == nil || !validTrainingScore(answer.Score) {
		return false, engine.ErrIncompleteSearch
	}
	for _, root := range roots[1:] {
		line := find(lines, root)
		if line == nil || !validTrainingScore(line.Score) {
			return false, engine.ErrIncompleteSearch
		}
	}
	// Do not record an attempt if restricting the roots lost a forced win.
	if best[0].Score.Kind == "mate" && relative(pos.Turn(), best[0].Score) > 0 &&
		(lines[0].Score.Kind != "mate" || relative(pos.Turn(), lines[0].Score) <= 0) {
		return false, engine.ErrIncompleteSearch
	}
	return acceptableTrainingScore(pos.Turn(), answer.Score, lines[0].Score), nil
}

func validTrainingScore(score engine.Score) bool {
	return score.Kind == "cp" || score.Kind == "draw" || (score.Kind == "mate" && score.Value != 0)
}

func acceptableTrainingScore(turn chess.Color, answer, best engine.Score) bool {
	if !validTrainingScore(answer) || !validTrainingScore(best) {
		return false
	}
	// Normalize terminal draws only for the existing training comparison.
	// Keep the original score kind intact in the saved engine evidence.
	if answer.Kind == "draw" {
		answer = engine.Score{Kind: "cp"}
	}
	if best.Kind == "draw" {
		best = engine.Score{Kind: "cp"}
	}
	got, want := relative(turn, answer), relative(turn, best)
	if answer.Kind == "cp" && best.Kind == "cp" {
		if answer.Tablebase && best.Tablebase {
			a, _ := expectedScore(turn, answer)
			b, _ := expectedScore(turn, best)
			return a >= b
		}
		return want-got <= 45 && (want < -80 || got >= -80) && (want < 150 || got >= 150)
	}
	if best.Kind == "mate" && want > 0 {
		return answer.Kind == "mate" && got > 0 && got <= want+2
	}
	if answer.Kind == "mate" && got < 0 {
		return best.Kind == "mate" && want < 0 && got <= want
	}
	return true
}

func (d *Detector) TrainingReply(ctx context.Context, pos *chess.Position) (string, error) {
	if len(pos.ValidMovesUnsafe()) == 0 {
		return "", nil
	}
	lines, err := d.search(ctx, pos, nil, 1, false)
	if err != nil {
		return "", err
	}
	return lines[0].UCI, nil
}
