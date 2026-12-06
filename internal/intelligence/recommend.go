package intelligence

import (
	"context"
	"errors"
	"slices"
	"strings"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

type Style string

const (
	StyleBest            Style = "Best"
	StyleAggressive      Style = "Aggressive"
	StyleHyperAggressive Style = "Hyper Aggressive"
	StyleDefensive       Style = "Defensive"
)

type Recommendation struct {
	Candidate
	LossCP     *int
	StyleScore int
	Sources    []string
	Evidence   StyleEvidence
}

type StyleEvidence struct {
	Check                bool
	MaterialOffer        bool
	KingZoneAttacks      int
	MajorThreats         int
	OpponentChecks       int
	OpponentReplies      int
	ReplySAN             string
	ReplyCaptureCP       int
	ReplyKingZoneAttacks int
}

// Recommend searches an independent study position. All ranked evaluations
// come from Stockfish. A nil or unavailable Patricia leaves Stockfish candidates.
func (d *Detector) Recommend(ctx context.Context, fen string, style Style, lossBudgetCP int, patricia engine.Analyzer) ([]Recommendation, error) {
	switch style {
	case StyleBest, StyleAggressive, StyleHyperAggressive, StyleDefensive:
	default:
		return nil, errors.New("unknown recommendation style")
	}
	if lossBudgetCP < 0 || lossBudgetCP > 150 {
		return nil, errors.New("evaluation loss budget must be between 0 and 150 centipawns")
	}
	setup, err := chess.FEN(fen)
	if err != nil {
		return nil, err
	}
	pos := chess.NewGame(setup).Position()
	legal := len(pos.ValidMovesUnsafe())
	if legal == 0 {
		return nil, nil
	}

	sources := make(map[string][]string)
	var roots []string
	if patricia != nil && (style == StyleAggressive || style == StyleHyperAggressive) {
		proposals, err := patricia.Analyze(ctx, engine.Search{FEN: pos.String(), LegalMoves: legal, Lines: min(3, legal)})
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err == nil {
			for _, line := range proposals.Lines {
				if len(line.Moves) == 0 {
					continue
				}
				move := line.Moves[0]
				if _, ok := legalMove(pos, move); !ok || len(sources[move]) != 0 {
					continue
				}
				if len(roots) == 3 {
					break
				}
				sources[move] = []string{"Patricia"}
				roots = append(roots, move)
			}
		}
	}
	baseline, err := d.search(ctx, pos, nil, 5-len(roots), true)
	if err != nil {
		return nil, err
	}
	verified := baseline
	if len(roots) > 0 {
		for _, candidate := range baseline {
			if len(sources[candidate.UCI]) == 0 {
				roots = append(roots, candidate.UCI)
			}
			sources[candidate.UCI] = append(sources[candidate.UCI], "Stockfish")
		}
		verified, err = d.search(ctx, pos, roots, len(roots), true)
		if err != nil {
			return nil, err
		}
		if verified[0].Depth < baseline[0].Depth {
			// Keep the deeper objective baseline when the combined search is shallower.
			verified = baseline
		}
	} else {
		for _, candidate := range baseline {
			sources[candidate.UCI] = []string{"Stockfish"}
		}
	}
	color := pos.Turn()
	best := verified[0]
	// Preserve a known mate or the unrestricted advantage if verification
	// cannot reproduce it within the requested loss budget.
	if materiallyWorse(color, best, baseline[0], lossBudgetCP+1) ||
		(baseline[0].Score.Kind == "mate" && relative(color, baseline[0].Score) > 0 &&
			materiallyWorse(color, best, baseline[0], 1)) {
		verified = baseline
		best = baseline[0]
	}

	out := make([]Recommendation, 0, len(verified))
	for i, candidate := range verified {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if style != StyleBest && i > 0 && !allowedStyleMove(color, candidate, best, lossBudgetCP) {
			continue
		}
		item := Recommendation{Candidate: candidate, Sources: sources[candidate.UCI]}
		if best.Score.Kind == "cp" && candidate.Score.Kind == "cp" {
			loss := max(0, relative(color, best.Score)-relative(color, candidate.Score))
			item.LossCP = &loss
		}
		if style != StyleBest {
			item.Evidence = d.styleEvidence(pos, candidate)
			item.StyleScore = styleScore(style, item.Evidence)
		}
		out = append(out, item)
	}
	if style != StyleBest {
		slices.SortStableFunc(out, func(a, b Recommendation) int { return b.StyleScore - a.StyleScore })
	}
	return out, nil
}

func allowedStyleMove(color chess.Color, move, best Candidate, budget int) bool {
	if materiallyWorse(color, move, best, budget+1) {
		return false
	}
	// Keep the objective best as fallback in losing positions. A style may not
	// promote another objectively losing line even when it fits the loss budget.
	return defensible(color, move, -100)
}

func (d *Detector) styleEvidence(pos *chess.Position, candidate Candidate) StyleEvidence {
	move, _ := legalMove(pos, candidate.UCI)
	after := pos.Update(&move)
	e := StyleEvidence{Check: move.HasTag(chess.Check), MaterialOffer: len(d.offers(pos, move)) > 0,
		KingZoneAttacks: kingPressure(after, pos.Turn()), OpponentReplies: len(after.ValidMovesUnsafe())}
	for reply := range after.ValidMovesIter {
		if reply.HasTag(chess.Check) {
			e.OpponentChecks++
		}
	}
	for _, target := range after.Board().AttacksFrom(move.S2()) {
		piece := after.Board().Piece(target)
		if piece.Color() == after.Turn() && pieceValue[piece.Type()] >= 320 {
			e.MajorThreats++
		}
	}
	if len(candidate.LineMoves) > 1 {
		reply, _ := legalMove(after, candidate.LineMoves[1])
		e.ReplySAN = san.Encode(after, &reply)
		if reply.HasTag(chess.EnPassant) {
			e.ReplyCaptureCP = 100
		} else {
			e.ReplyCaptureCP = pieceValue[after.Board().Piece(reply.S2()).Type()]
		}
		e.ReplyKingZoneAttacks = kingPressure(after.Update(&reply), after.Turn())
	}
	return e
}

func kingPressure(pos *chess.Position, attacker chess.Color) int {
	pieces := pos.Board().SquareMap()
	var king chess.Square
	for sq, piece := range pieces {
		if piece.Color() == attacker.Other() && piece.Type() == chess.King {
			king = sq
			break
		}
	}
	var targets [64]bool
	for sq, piece := range pieces {
		if piece.Color() != attacker {
			continue
		}
		for _, target := range pos.Board().AttacksFrom(sq) {
			if target.File()-king.File() >= -1 && target.File()-king.File() <= 1 &&
				target.Rank()-king.Rank() >= -1 && target.Rank()-king.Rank() <= 1 {
				targets[target] = true
			}
		}
	}
	total := 0
	for _, attacked := range targets {
		if attacked {
			total++
		}
	}
	return total
}

func styleScore(style Style, e StyleEvidence) int {
	attack := 4*e.KingZoneAttacks + 9*min(3, e.MajorThreats) + max(0, 14-e.OpponentReplies)
	if e.Check {
		attack += 18
	}
	switch style {
	case StyleAggressive:
		if e.MaterialOffer {
			attack += 12
		}
		return min(100, attack)
	case StyleHyperAggressive:
		if e.MaterialOffer {
			attack += 22
		}
		return min(100, attack+4*min(4, e.MajorThreats))
	case StyleDefensive:
		score := 100 - 7*e.ReplyKingZoneAttacks - 6*min(5, e.OpponentChecks) - min(25, e.ReplyCaptureCP/20)
		if strings.HasSuffix(e.ReplySAN, "+") {
			score -= 10
		}
		return max(0, score)
	}
	return 0
}
