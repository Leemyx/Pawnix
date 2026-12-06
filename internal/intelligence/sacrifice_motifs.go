package intelligence

import (
	"fmt"
	"slices"

	"github.com/corentings/chess/v2"
)

// sacrificeMotifs records specific geometry observed in the verified line.
// Motifs annotate the material and evaluation proof and never award a grade.
func sacrificeMotifs(root *chess.Position, played chess.Move, accepted Candidate) []string {
	var motifs []string
	if accepted.Score.Kind == "mate" {
		motifs = append(motifs, "Mating combination")
	}
	mover := root.Turn()
	child := root.Update(&played)
	response := child
	var acceptance chess.Move
	if played.Promo() != chess.NoPieceType {
		motifs = append(motifs, "Promotion")
	}
	for i, name := range accepted.LineMoves[:min(6, len(accepted.LineMoves))] {
		move, ok := legalMove(response, name)
		if !ok {
			break
		}
		if i == 0 {
			acceptance = move
		}
		if i == 0 && move.HasTag(chess.Capture) && accepted.Score.Kind == "mate" {
			motifs = append(motifs, "Decoy in the verified mating line")
		}
		if i == 1 && move.HasTag(chess.Check) &&
			slices.Contains(child.Board().AttacksFrom(acceptance.S1()), move.S2()) &&
			!slices.Contains(response.Board().AttacksFrom(acceptance.S2()), move.S2()) {
			motifs = append(motifs, "Deflection removes coverage of the checking square")
		}
		if response.Turn() == mover {
			if i == 1 {
				for from, piece := range child.Board().SquareMap() {
					if piece.Color() != mover || (piece.Type() != chess.Bishop && piece.Type() != chess.Rook && piece.Type() != chess.Queen) ||
						!slices.Contains(child.Board().AttacksFrom(from), acceptance.S2()) {
						continue
					}
					if root.Board().Piece(from) == piece && !slices.Contains(root.Board().AttacksFrom(from), acceptance.S2()) {
						motifs = append(motifs, fmt.Sprintf("Discovered line from %s after the offer", from))
					}
				}
			}
			if move.Promo() != chess.NoPieceType && !slices.Contains(motifs, "Promotion") {
				motifs = append(motifs, "Promotion")
			}
			if move.S2() == played.S1() && response.Board().Piece(played.S1()) == chess.NoPiece &&
				!slices.Contains(motifs, "Clears the original square for the continuation") {
				motifs = append(motifs, "Clears the original square for the continuation")
			}
		}
		response = response.Update(&move)
	}
	for from, piece := range root.Board().SquareMap() {
		if piece.Color() != mover.Other() || (piece.Type() != chess.Bishop && piece.Type() != chess.Rook && piece.Type() != chess.Queen) ||
			child.Board().Piece(from) != piece {
			continue
		}
		covered := child.Board().AttacksFrom(from)
		if !slices.Contains(covered, played.S2()) {
			continue
		}
		for _, target := range root.Board().AttacksFrom(from) {
			if target == played.S1() || target == played.S2() || root.Board().Piece(target).Color() != mover ||
				root.Board().Piece(target) != child.Board().Piece(target) || slices.Contains(covered, target) {
				continue
			}
			motifs = append(motifs, fmt.Sprintf("Interference blocks the attack from %s to %s", from, target))
		}
	}
	slices.Sort(motifs)
	return slices.Compact(motifs)
}
