package intelligence

import (
	"fmt"
	"slices"
	"strings"

	"github.com/corentings/chess/v2"
)

const backRankMateNote = "Back-rank checkmate: the king’s own pieces block its escape squares."
const kingPinPrefix = "Line pin to the king:"
const skewerCapturePrefix = "Skewer:"

func magnitude(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func gap(a, b chess.Square) int {
	return max(magnitude(int(a.File()-b.File())), magnitude(int(a.Rank()-b.Rank())))
}
func central(s chess.Square) bool {
	return s.File() >= chess.FileC && s.File() <= chess.FileF && s.Rank() >= chess.Rank3 && s.Rank() <= chess.Rank6
}

func (d *Detector) describeVerified(pos *chess.Position, candidate, best Candidate, sources []string, profile StyleProfile) VerifiedMove {
	evidence := d.styleEvidence(pos, candidate)
	move, _ := legalMove(pos, candidate.UCI)
	after := pos.Update(&move)
	color := pos.Turn()
	item := VerifiedMove{UCI: candidate.UCI, SAN: candidate.SAN, Score: candidate.Score, Depth: candidate.Depth, PV: candidate.Variation,
		Moves: candidate.lineMoves, Sources: sources, Verified: true, Confidence: "Stockfish search"}
	if candidate.Depth >= d.options.VerifyDepth {
		item.Confidence = "Target depth reached"
	}
	if candidate.Score.Kind == "cp" && best.Score.Kind == "cp" {
		loss := max(0, relative(color, best.Score)-relative(color, candidate.Score))
		item.LossCP = &loss
	}
	item.Scores.Aggression = styleScore(StyleAggressive, evidence)
	item.Scores.Defense = styleScore(StyleDefensive, evidence)
	item.Scores.Initiative = min(100, 7*evidence.KingZoneAttacks+max(0, 32-evidence.OpponentReplies))
	item.Scores.KingSafety = max(0, 100-10*kingPressure(after, color.Other())-6*min(5, evidence.OpponentChecks))
	item.Scores.Objective = 100
	if item.LossCP != nil {
		item.Scores.Objective = max(0, 100-*item.LossCP)
	}
	if evidence.ReplySAN != "" {
		item.CoachingFacts = append(item.CoachingFacts, CoachingFact{EvidenceContext, "Stockfish reply: " + evidence.ReplySAN})
	}
	if evidence.MaterialOffer {
		item.CoachingFacts = append(item.CoachingFacts, CoachingFact{EvidenceContext, "Legal material offer"})
	}
	if evidence.KingZoneAttacks > 0 {
		item.CoachingFacts = append(item.CoachingFacts, CoachingFact{EvidenceThreat, fmt.Sprintf("%d attacked squares near the opposing king", evidence.KingZoneAttacks)})
	}
	score, tactics := tacticalFacts(pos, move, after, evidence)
	item.Scores.Tactical = score
	item.CoachingFacts = append(item.CoachingFacts, tactics...)
	if candidate.Score.Kind == "mate" && relative(color, candidate.Score) > 0 {
		item.Scores.Tactical = 100
		item.CoachingFacts = append(item.CoachingFacts, CoachingFact{EvidenceThreat, fmt.Sprintf("Stockfish finds mate in %d", relative(color, candidate.Score))})
	}
	if candidate.Verification != nil {
		item.Scores.Brilliance = candidate.Brilliance
		item.CoachingFacts = append(item.CoachingFacts, CoachingFact{EvidenceSacrifice, fmt.Sprintf("Verified sacrifice: %s (%s)", candidate.Verification.Acceptance.SAN, candidate.Verification.Compensation)})
	}
	item.Scores.Positional, item.Scores.Endgame = positionalEvidence(pos, move, after)
	if slices.Contains(sources, "Maia") {
		item.Scores.Human = 100
		item.CoachingFacts = append(item.CoachingFacts, CoachingFact{EvidenceContext, "Predicted by the selected Maia rating model"})
	} else {
		// Practicality favors sound lines without an offer or many forcing replies.
		item.Scores.Human = 65 - 5*min(5, evidence.OpponentChecks)
		if evidence.MaterialOffer {
			item.Scores.Human -= 15
		}
	}
	item.RankScore = recommendationScore(profile, item.Scores, evidence)
	item.Evidence = evidenceText(item.CoachingFacts)
	return item
}

func tacticalEvidence(pos *chess.Position, move chess.Move, after *chess.Position, e StyleEvidence) (int, []string) {
	score, facts := tacticalFacts(pos, move, after, e)
	return score, evidenceText(facts)
}

func tacticalFacts(pos *chess.Position, move chess.Move, after *chess.Position, e StyleEvidence) (int, []CoachingFact) {
	var notes []CoachingFact
	score := 0
	kingPin := false
	if e.Check {
		score += 24
		notes = append(notes, CoachingFact{EvidenceThreat, "Check"})
	}
	if move.HasTag(chess.Capture) {
		score += 12
	}
	movedCheck := slices.ContainsFunc(after.Board().AttacksFrom(move.S2()), func(target chess.Square) bool {
		piece := after.Board().Piece(target)
		return piece.Color() == after.Turn() && piece.Type() == chess.King
	})
	if e.MajorThreats+boolInt(movedCheck) >= 2 {
		score += 28
		notes = append(notes, CoachingFact{EvidenceThreat, "Double attack by the moved piece"})
	}
	if move.Promo() != chess.NoPieceType {
		score += 20
		notes = append(notes, CoachingFact{EvidenceContext, "Promotion"})
	}
	for from, piece := range after.Board().SquareMap() {
		if piece.Color() != pos.Turn() || (piece.Type() != chess.Bishop && piece.Type() != chess.Rook && piece.Type() != chess.Queen) {
			continue
		}
		for _, target := range after.Board().AttacksFrom(from) {
			front := after.Board().Piece(target)
			if front.Color() != pos.Turn().Other() {
				continue
			}
			if e.Check && front.Type() == chess.King && piece.Type() != chess.Bishop &&
				from.Rank() == target.Rank() && backRankMate(after, target) && !slices.Contains(notes, CoachingFact{EvidenceThreat, backRankMateNote}) {
				notes = append(notes, CoachingFact{EvidenceThreat, backRankMateNote})
			}
			df, dr := int(target.File()-from.File()), int(target.Rank()-from.Rank())
			if df != 0 {
				df /= magnitude(df)
			}
			if dr != 0 {
				dr /= magnitude(dr)
			}
			for f, r := int(target.File())+df, int(target.Rank())+dr; f >= 0 && f < 8 && r >= 0 && r < 8; f, r = f+df, r+dr {
				rearSquare := chess.NewSquare(chess.File(f), chess.Rank(r))
				rear := after.Board().Piece(rearSquare)
				if rear == chess.NoPiece {
					continue
				}
				if rear.Color() == front.Color() {
					if rear.Type() == chess.King && front.Type() != chess.King {
						notes = append(notes, CoachingFact{EvidenceThreat, fmt.Sprintf("%s the piece on %s cannot leave the line from %s without exposing its king on %s to check.", kingPinPrefix, target, from, rearSquare)})
						kingPin = true
					}
					if (front.Type() == chess.King || pieceValue[front.Type()] > pieceValue[rear.Type()]) &&
						rear.Type() != chess.King && !slices.Contains(notes, CoachingFact{EvidenceContext, "Skewer geometry"}) {
						notes = append(notes, CoachingFact{EvidenceContext, "Skewer geometry"})
						score += 14
					}
					if e.Check && front.Type() == chess.King && rear.Type() != chess.King && skewerCaptureAvailable(after, from, rearSquare) {
						notes = append(notes, CoachingFact{EvidenceThreat, fmt.Sprintf("%s after any legal reply to the check on %s, the piece on %s can capture the piece on %s.", skewerCapturePrefix, target, from, rearSquare)})
					}
				}
				break
			}
			if from == move.S2() || pos.Board().Piece(from) != piece ||
				slices.Contains(pos.Board().AttacksFrom(from), target) {
				continue
			}
			if front.Type() == chess.King && e.Check && !slices.Contains(notes, CoachingFact{EvidenceThreat, "Discovered check"}) {
				notes = append(notes, CoachingFact{EvidenceThreat, "Discovered check"})
				score += 20
			}
			if front.Type() == chess.Queen || front.Type() == chess.Rook {
				name := "rook"
				if front.Type() == chess.Queen {
					name = "queen"
				}
				notes = append(notes, CoachingFact{EvidenceThreat, fmt.Sprintf("Discovered attack geometry: a line from %s opened toward the opposing %s on %s.", from, name, target)})
			}
		}
	}
	if kingPin {
		score += 18
	}
	if strings.HasSuffix(e.ReplySAN, "#") {
		score = 0
	}
	slices.SortFunc(notes, func(a, b CoachingFact) int { return strings.Compare(a.Text, b.Text) })
	return min(100, score), notes
}

func skewerCaptureAvailable(pos *chess.Position, attacker, target chess.Square) bool {
	replies := pos.ValidMovesUnsafe()
	if len(replies) == 0 {
		return false
	}
	for _, reply := range replies {
		after := pos.Update(&reply)
		if !slices.ContainsFunc(after.ValidMovesUnsafe(), func(move chess.Move) bool {
			return move.S1() == attacker && move.S2() == target && move.HasTag(chess.Capture)
		}) {
			return false
		}
	}
	return true
}

func backRankMate(pos *chess.Position, king chess.Square) bool {
	home, inward := chess.Rank1, chess.Rank2
	if pos.Turn() == chess.Black {
		home, inward = chess.Rank8, chess.Rank7
	}
	if king.Rank() != home {
		return false
	}
	file := int(king.File())
	for neighbor := max(0, file-1); neighbor <= min(7, file+1); neighbor++ {
		square := chess.NewSquare(chess.File(neighbor), inward)
		if pos.Board().Piece(square).Color() != pos.Turn() {
			return false
		}
	}
	return len(pos.ValidMovesUnsafe()) == 0
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func positionalEvidence(pos *chess.Position, move chess.Move, after *chess.Position) (int, int) {
	color := pos.Turn()
	board := after.Board()
	piece := board.Piece(move.S2())
	positional, endgame := 40, 35
	if central(move.S2()) && !central(move.S1()) {
		positional += 20
	}
	for _, target := range board.AttacksFrom(move.S2()) {
		if central(target) {
			positional += 4
		}
		if board.Piece(target).Color() == color {
			positional += 2
		}
	}
	if piece.Type() == chess.Rook {
		open := true
		for sq, p := range board.SquareMap() {
			if p.Type() == chess.Pawn && sq.File() == move.S2().File() {
				open = false
				break
			}
		}
		if open {
			positional += 16
		}
	}
	if piece.Type() == chess.King {
		if central(move.S2()) {
			endgame += 22
		}
		for sq, p := range board.SquareMap() {
			if p.Color() != color && p.Type() == chess.King && gap(sq, move.S2()) == 2 &&
				(sq.File() == move.S2().File() || sq.Rank() == move.S2().Rank()) {
				endgame += 18
				break
			}
		}
	}
	if piece.Type() == chess.Pawn {
		passed := true
		advance := int(move.S2().Rank())
		if color == chess.Black {
			advance = 7 - advance
		}
		for sq, p := range board.SquareMap() {
			if p.Color() != color && p.Type() == chess.Pawn && magnitude(int(sq.File()-move.S2().File())) <= 1 &&
				((color == chess.White && sq.Rank() > move.S2().Rank()) || (color == chess.Black && sq.Rank() < move.S2().Rank())) {
				passed = false
				break
			}
		}
		if passed {
			endgame += 8 + advance*6
			positional += 8
		}
	}
	if move.Promo() != chess.NoPieceType {
		endgame += 45
	}
	return min(100, positional), min(100, endgame)
}
