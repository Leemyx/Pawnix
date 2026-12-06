package intelligence

import (
	"errors"
	"slices"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

// RankVerified reorders an existing Stockfish snapshot without starting a
// second engine job or changing its evaluations.
func RankVerified(fen, style string, verified []engine.Line) (string, []engine.Line, error) {
	setup, err := chess.FEN(fen)
	if err != nil {
		return "", nil, err
	}
	pos := chess.NewGame(setup).Position()
	if style == "Automatic" {
		style = string(StyleBest)
		board := pos.Board()
		for from, piece := range board.SquareMap() {
			if piece.Color() == pos.Turn() {
				continue
			}
			for _, target := range board.AttacksFrom(from) {
				if king := board.Piece(target); king.Color() == pos.Turn() && king.Type() == chess.King {
					style = string(StyleDefensive)
				}
			}
		}
		if style == string(StyleBest) && len(verified) > 0 && len(verified[0].Moves) > 0 {
			move, ok := legalMove(pos, verified[0].Moves[0])
			if ok && move.HasTag(chess.Check) && verified[0].Score.Kind == "cp" && relative(pos.Turn(), verified[0].Score) >= 75 {
				style = string(StyleAggressive)
			}
		}
	}
	switch Style(style) {
	case StyleBest, StyleAggressive, StyleHyperAggressive, StyleDefensive:
	default:
		return "", nil, errors.New("unknown recommendation style")
	}
	if len(verified) == 0 || Style(style) == StyleBest {
		return style, verified, nil
	}
	type ranked struct {
		line  engine.Line
		score int
	}
	var results []ranked
	best := Candidate{Score: verified[0].Score}
	detector := Detector{options: DefaultOptions()}
	for i, line := range verified {
		if len(line.Moves) == 0 {
			continue
		}
		if _, ok := legalMove(pos, line.Moves[0]); !ok {
			return "", nil, errors.New("candidate does not match the board position")
		}
		if len(line.Moves) > 1 {
			move, _ := legalMove(pos, line.Moves[0])
			if _, ok := legalMove(pos.Update(&move), line.Moves[1]); !ok {
				return "", nil, errors.New("candidate reply does not match the board position")
			}
		}
		candidate := Candidate{UCI: line.Moves[0], Score: line.Score, LineMoves: line.Moves}
		if i == 0 || allowedStyleMove(pos.Turn(), candidate, best, 60) {
			results = append(results, ranked{line, styleScore(Style(style), detector.styleEvidence(pos, candidate))})
		}
	}
	slices.SortStableFunc(results, func(a, b ranked) int { return b.score - a.score })
	lines := make([]engine.Line, len(results))
	for i, result := range results {
		lines[i] = result.line
		lines[i].Rank = i + 1
	}
	return style, lines, nil
}
