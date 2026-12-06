package intelligence

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/corentings/chess/v2"
)

func simpleClockGame(control string) bool {
	base, increment, hasIncrement := strings.Cut(control, "+")
	seconds, err := strconv.Atoi(base)
	if err != nil || seconds < 180 || seconds > 86400 {
		return false
	}
	if hasIncrement {
		amount, err := strconv.Atoi(increment)
		return err == nil && amount >= 0 && amount < 30
	}
	return true
}

func moveClock(move *chess.Move) *int {
	value, ok := move.GetCommand("clk")
	if !ok {
		return nil
	}
	fields := strings.Split(value, ":")
	if len(fields) != 3 {
		return nil
	}
	hours, errH := strconv.Atoi(fields[0])
	minutes, errM := strconv.Atoi(fields[1])
	seconds, errS := strconv.ParseFloat(fields[2], 64)
	if errH != nil || errM != nil || errS != nil || hours < 0 || hours > 24 || minutes < 0 || minutes >= 60 || !(seconds >= 0 && seconds < 60) {
		return nil
	}
	total := hours*3600 + minutes*60 + int(seconds)
	return &total
}

func profileMotifs(pos *chess.Position, played chess.Move, review Review, clock *int) map[string]string {
	color := pos.Turn()
	best, _ := legalMove(pos, review.Best.UCI)
	afterBest, afterPlayed := pos.Update(&best), pos.Update(&played)
	found := make(map[string]string)
	phase := profilePhase(pos)
	found[phase] = "Stockfish finds a stronger alternative in the " + phase + "."

	if review.Best.Score.Kind == "mate" && relative(color, review.Best.Score) > 0 &&
		(review.Played.Score.Kind != "mate" || relative(color, review.Played.Score) < 0) {
		found["missed_mate"] = fmt.Sprintf("The alternative forces mate in %d.", relative(color, review.Best.Score))
	}
	if review.Best.Score.Kind == "cp" && review.Played.Score.Kind == "cp" &&
		relative(color, review.Best.Score) >= 200 && relative(color, review.Played.Score) <= 75 {
		found["conversion"] = "The best line keeps a clear advantage that the played line gives up."
	}
	if forkPays(pos, best, review.Best.LineMoves) && !forkPays(pos, played, review.Played.LineMoves) {
		found["fork"] = "The best line uses one piece to attack multiple valuable targets and wins material with that piece."
	} else if newThreats(pos, afterBest, afterPlayed, color) >= 2 {
		found["double_attack"] = "The best move creates multiple new threats against valuable pieces."
	}

	if hasKingPin(pos, best) && !hasKingPin(pos, played) {
		found["pin"] = "The stronger move creates or maintains a line pin to the king."
	} else if len(review.Played.LineMoves) > 1 && len(review.Best.LineMoves) > 1 {
		reply, _ := legalMove(afterPlayed, review.Played.LineMoves[1])
		bestReply, _ := legalMove(afterBest, review.Best.LineMoves[1])
		if hasKingPin(afterPlayed, reply) && !hasKingPin(afterBest, bestReply) {
			found["pin"] = "The played line allows a king pin absent from the best continuation."
		}
	}

	commonLength := min(len(review.Played.LineMoves), len(review.Best.LineMoves))
	playedMaterial := lineMaterial(pos, review.Played.LineMoves[:commonLength])
	bestMaterial := lineMaterial(pos, review.Best.LineMoves[:commonLength])
	if commonLength >= 2 && playedMaterial <= -150 && bestMaterial-playedMaterial >= 150 {
		found["material_loss"] = "The short Stockfish line loses material that the best line preserves."
		if len(review.Played.LineMoves) > 1 {
			reply, _ := legalMove(afterPlayed, review.Played.LineMoves[1])
			if reply.HasTag(chess.Capture) && pieceValue[afterPlayed.Board().Piece(reply.S2()).Type()] >= 320 {
				target := reply.S2()
				if !geometricallyDefended(afterPlayed, target, color) {
					found["hanging"] = fmt.Sprintf("Stockfish immediately captures the undefended piece on %s.", target)
				}
				if pos.Board().Piece(target) == afterPlayed.Board().Piece(target) && played.S2() != target &&
					canCaptureFrom(pos, reply.S1(), target) {
					found["ignored_threat"] = fmt.Sprintf("The played move leaves the existing geometric capture on %s available and Stockfish uses it.", target)
				}
			}
		}
	}

	if phase != "endgame" {
		if kingPressure(afterPlayed, color.Other())-kingPressure(afterBest, color.Other()) >= 2 ||
			(review.Played.Score.Kind == "mate" && relative(color, review.Played.Score) < 0 &&
				review.Best.Score.Kind == "cp") {
			found["king_safety"] = "The played line gives the opponent stronger access to the king."
		}
	}
	if phase == "opening" {
		if developsMinor(pos, best) && !developsMinor(pos, played) {
			found["development"] = "Stockfish prefers developing a minor piece from its original square."
		}
		if centerControl(afterBest, color)-centerControl(afterPlayed, color) >= 2 {
			found["center"] = "The better move controls at least two more of the four central squares."
		}
	}
	if clock != nil && *clock < 30 {
		found["time_pressure"] = fmt.Sprintf("The clock annotation after your previous move showed %d seconds.", *clock)
	}
	return found
}

func profilePhase(pos *chess.Position) string {
	nonPawn := 0
	for _, piece := range pos.Board().SquareMap() {
		if piece.Type() != chess.Pawn {
			nonPawn += pieceValue[piece.Type()]
		}
	}
	if nonPawn <= 2600 {
		return "endgame"
	}
	fields := strings.Fields(pos.String())
	fullMove, _ := strconv.Atoi(fields[5])
	if fullMove <= 12 {
		return "opening"
	}
	return "middlegame"
}

func lineMaterial(pos *chess.Position, line []string) int {
	color := pos.Turn()
	length := min(6, len(line))
	if length > 2 {
		length -= length % 2
	}
	_, end, err := replay(pos, line[:length])
	if err != nil {
		return 0
	}
	return material(end, color) - material(pos, color)
}

func hasKingPin(pos *chess.Position, move chess.Move) bool {
	after := pos.Update(&move)
	_, notes := tacticalEvidence(pos, move, after, StyleEvidence{})
	return slices.ContainsFunc(notes, func(note string) bool { return strings.HasPrefix(note, kingPinPrefix) })
}

func forkPays(pos *chess.Position, move chess.Move, line []string) bool {
	if len(line) < 4 || lineMaterial(pos, line) < 100 {
		return false
	}
	after := pos.Update(&move)
	piece := after.Board().Piece(move.S2())
	targets := valuableTargets(after, move.S2(), piece.Color())
	if len(targets) < 2 {
		return false
	}
	reply, _ := legalMove(after, line[1])
	continuation, _ := legalMove(after.Update(&reply), line[2])
	return continuation.S1() == move.S2() && continuation.HasTag(chess.Capture) && slices.Contains(targets, continuation.S2())
}

func valuableTargets(pos *chess.Position, from chess.Square, color chess.Color) []chess.Square {
	var targets []chess.Square
	for _, square := range pos.Board().AttacksFrom(from) {
		target := pos.Board().Piece(square)
		if target.Color() == color.Other() && (target.Type() == chess.King || pieceValue[target.Type()] >= 320) {
			targets = append(targets, square)
		}
	}
	return targets
}

func threatenedTargets(pos *chess.Position, color chess.Color) [64]bool {
	var targets [64]bool
	for square, piece := range pos.Board().SquareMap() {
		if piece.Color() == color {
			for _, target := range valuableTargets(pos, square, color) {
				targets[target] = true
			}
		}
	}
	return targets
}

func newThreats(before, best, played *chess.Position, color chess.Color) int {
	prior := threatenedTargets(before, color)
	actually := threatenedTargets(played, color)
	total := 0
	for square, attacked := range threatenedTargets(best, color) {
		if attacked && !prior[square] && !actually[square] && before.Board().Piece(chess.Square(square)) ==
			best.Board().Piece(chess.Square(square)) {
			total++
		}
	}
	return total
}

func geometricallyDefended(pos *chess.Position, square chess.Square, color chess.Color) bool {
	for from, piece := range pos.Board().SquareMap() {
		if from != square && piece.Color() == color && canCaptureFrom(pos, from, square) {
			return true
		}
	}
	return false
}

func canCaptureFrom(pos *chess.Position, from, target chess.Square) bool {
	return slices.Contains(pos.Board().AttacksFrom(from), target)
}

func developsMinor(pos *chess.Position, move chess.Move) bool {
	rank := chess.Rank1
	if pos.Turn() == chess.Black {
		rank = chess.Rank8
	}
	from := move.S1()
	if from.Rank() != rank || move.S2().Rank() == rank {
		return false
	}
	switch pos.Board().Piece(from).Type() {
	case chess.Knight:
		return from.File() == chess.FileB || from.File() == chess.FileG
	case chess.Bishop:
		return from.File() == chess.FileC || from.File() == chess.FileF
	}
	return false
}

func centerControl(pos *chess.Position, color chess.Color) int {
	count := 0
	for _, square := range []chess.Square{chess.D4, chess.E4, chess.D5, chess.E5} {
		if pos.Board().Piece(square).Color() == color || geometricallyDefended(pos, square, color) {
			count++
		}
	}
	return count
}
