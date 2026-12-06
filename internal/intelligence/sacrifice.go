package intelligence

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/corentings/chess/v2"
)

type Sacrifice struct {
	Motifs              []string `json:"Motifs,omitempty"`
	Acceptance          Candidate
	Rejection           *Candidate
	RejectionsChecked   int
	RejectionsAvailable int
	MaterialCommittedCP int
	Compensation        string
}

var pieceValue = [...]int{chess.Pawn: 100, chess.Knight: 320, chess.Bishop: 330, chess.Rook: 500, chess.Queen: 900, chess.King: 0}

func material(pos *chess.Position, color chess.Color) int {
	total := 0
	for _, piece := range pos.Board().SquareMap() {
		if piece.Color() == color {
			total += pieceValue[piece.Type()]
		} else {
			total -= pieceValue[piece.Type()]
		}
	}
	return total
}

func (d *Detector) offers(pos *chess.Position, move chess.Move) []string {
	after := pos.Update(&move)
	color := pos.Turn()
	before := material(pos, color)
	previouslyHanging := make(map[chess.Square]bool)
	fields := strings.Fields(pos.String())
	fields[1], fields[3] = color.Other().String(), "-"
	var hypothetical chess.Position
	if hypothetical.UnmarshalText([]byte(strings.Join(fields, " "))) == nil {
		for capture := range hypothetical.ValidMovesIter {
			if capture.HasTag(chess.Capture) {
				previouslyHanging[capture.S2()] = true
			}
		}
	}
	var accepts []string
	for reply := range after.ValidMovesIter {
		offered := after.Board().Piece(reply.S2())
		if !reply.HasTag(chess.Capture) || offered.Color() != color || pieceValue[offered.Type()] < 300 ||
			(reply.S2() != move.S2() && previouslyHanging[reply.S2()]) {
			continue
		}
		if before-material(after.Update(&reply), color) >= d.options.InvestmentCP {
			accepts = append(accepts, uci.Encode(after, &reply))
		}
	}
	return accepts
}

func (d *Detector) verifySacrifice(ctx context.Context, pos *chess.Position, candidate *Candidate) error {
	move, _ := legalMove(pos, candidate.UCI)
	accepts := d.offers(pos, move)
	if len(accepts) == 0 || len(accepts) > 16 {
		return nil
	}
	child := pos.Update(&move)
	ctx = withHistoryContinuation(ctx, pos, move, child)
	found, err := d.search(ctx, child, accepts, 1, true)
	if err != nil {
		return err
	}
	top := found[0]
	color := pos.Turn()
	if top.Depth < max(d.options.ProbeDepth+1, d.options.VerifyDepth-2) || !defensible(color, top, d.options.MinSoundCP) ||
		(candidate.Score.Kind == "mate" && top.Score.Kind != "mate") {
		return nil
	}
	// Check a short verified continuation across the entire board. Ordinary
	// recaptures or immediate material refunds erase the net investment.
	_, end, err := replay(child, top.LineMoves[:min(4, len(top.LineMoves))])
	if err != nil {
		return err
	}
	investment := material(pos, color) - material(end, color)
	if investment < d.options.InvestmentCP || (top.Score.Kind != "mate" && len(top.LineMoves) < 3) {
		return nil
	}
	result := &Sacrifice{Acceptance: top, MaterialCommittedCP: investment, Compensation: "engine-supported compensation"}
	if top.Score.Kind == "mate" {
		result.Compensation = "forced mate"
	} else {
		for i := 1; i < len(top.Variation); i += 2 {
			if strings.HasSuffix(top.Variation[i], "+") {
				result.Compensation = "forcing check in the verified line"
				break
			}
		}
	}
	if err := d.verifyRejection(ctx, child, accepts, result); err != nil {
		return err
	}
	if result.Rejection != nil && (result.Rejection.Depth < d.options.VerifyDepth-2 ||
		!defensible(color, *result.Rejection, d.options.MinSoundCP)) {
		return nil
	}
	// Experience only affects the evidence threshold for the label.
	score := 60 + min(24, investment/30)
	if result.Compensation == "forced mate" {
		score += 16
	} else if result.Compensation != "engine-supported compensation" {
		score += 8
	}
	minScore := 70 + d.options.Experience*4 + max(0, d.options.Rating-1600)/200
	if score >= minScore {
		candidate.Brilliance = min(100, score)
		result.Motifs = sacrificeMotifs(pos, move, top)
		candidate.Verification = result
	}
	return nil
}

func (d *Detector) verifyRejection(ctx context.Context, child *chess.Position, accepts []string, result *Sacrifice) error {
	type reply struct {
		name     string
		priority int
	}
	var alternatives []reply
	for move := range child.ValidMovesIter {
		name := uci.Encode(child, &move)
		if slices.Contains(accepts, name) {
			continue
		}
		priority := 0
		if move.HasTag(chess.Capture) {
			priority += 1
		}
		if move.HasTag(chess.Check) {
			priority += 2
		}
		alternatives = append(alternatives, reply{name, priority})
	}
	sort.Slice(alternatives, func(i, j int) bool {
		if alternatives[i].priority != alternatives[j].priority {
			return alternatives[i].priority > alternatives[j].priority
		}
		return alternatives[i].name < alternatives[j].name
	})
	result.RejectionsAvailable = len(alternatives)
	roots := make([]string, 0, min(16, len(alternatives)))
	for _, alternative := range alternatives[:min(16, len(alternatives))] {
		roots = append(roots, alternative.name)
	}
	if len(roots) == 0 {
		return nil
	}
	found, err := d.search(ctx, child, roots, 1, true)
	if err != nil {
		return err
	}
	result.RejectionsChecked = len(roots)
	result.Rejection = &found[0]
	return nil
}
