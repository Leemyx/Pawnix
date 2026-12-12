package intelligence

import (
	"strings"

	"github.com/corentings/chess/v2"
)

// BeginnerCue uses only the played move and its recorded legal reply.
// Never infer an exchange result from the first capture.
func BeginnerCue(fen, played string, variation []string) string {
	setup, err := chess.FEN(fen)
	if err != nil {
		return ""
	}
	pos := chess.NewGame(setup).Position()
	move, ok := legalMove(pos, played)
	if !ok || len(variation) == 0 || san.Encode(pos, &move) != variation[0] {
		return ""
	}
	names := map[chess.PieceType]string{chess.Pawn: "pawn", chess.Knight: "knight", chess.Bishop: "bishop",
		chess.Rook: "rook", chess.Queen: "queen", chess.King: "king"}
	piece := names[pos.Board().Piece(move.S1()).Type()]
	after := pos.Update(&move)
	if strings.HasSuffix(variation[0], "#") {
		return "Checkmate. The other king is in check and has no legal escape. Look for the pieces covering its escape squares."
	}
	if len(after.ValidMovesUnsafe()) == 0 {
		return "Stalemate. The other king is safe but the opponent cannot move. That makes the game a draw."
	}
	if len(variation) > 1 {
		for reply := range after.ValidMovesIter {
			if san.Encode(after, &reply) != variation[1] {
				continue
			}
			attacker := names[after.Board().Piece(reply.S1()).Type()]
			if strings.HasSuffix(variation[1], "#") {
				return "The opponent can give checkmate with the " + attacker + ". Go back one move and look for a way to stop that check."
			}
			if reply.HasTag(chess.Capture) {
				target := names[after.Board().Piece(reply.S2()).Type()]
				if reply.HasTag(chess.EnPassant) {
					target = "pawn"
				}
				return "The opponent can take your " + target + " with a " + attacker + ". Before moving, check whether you can take that piece back safely."
			}
			if reply.HasTag(chess.Check) {
				return "The opponent can give check. Look for a safe square for your king, a way to block the check or a way to take the attacker."
			}
		}
	}
	if move.Promo() != chess.NoPieceType {
		return "Your pawn became a " + names[move.Promo()] + ". Check whether the opponent still has a legal move."
	}
	if move.HasTag(chess.KingSideCastle) || move.HasTag(chess.QueenSideCastle) {
		return "Castling moved your king and rook together. Check which pawns now shelter your king."
	}
	if move.HasTag(chess.Check) {
		return "You gave check. Look for every way the opponent could make their king safe."
	}
	return "Find the " + piece + " that just moved. Which squares did it stop protecting? Check what the opponent can take before choosing your next move."
}
