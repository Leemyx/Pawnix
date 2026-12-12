package gamepgn

import (
	"regexp"
	"strings"

	"github.com/corentings/chess/v2"
)

// Outcome returns the recorded result after legal replay. The chess library can
// miss the draw marker and does not use the Result tag to set Game.Outcome.
func Outcome(game *chess.Game, pgn string) chess.Outcome {
	if result := game.Outcome(); completed(result) {
		return result
	}
	declared := chess.Outcome(strings.TrimSpace(game.GetTagPair("Result")))
	if !completed(declared) && !strings.Contains(pgn, string(chess.Draw)) {
		return chess.NoOutcome
	}
	token := chess.Outcome(lastMainlineToken(pgn))
	if token == chess.NoOutcome || (completed(token) && declared != "" && declared != token) {
		return chess.NoOutcome
	}
	if completed(token) {
		return token
	}
	if completed(declared) {
		return declared
	}
	return chess.NoOutcome
}

func completed(result chess.Outcome) bool {
	return result == chess.WhiteWon || result == chess.BlackWon || result == chess.Draw
}

// Tags, comments and recursive annotation variations cannot terminate the game.
var pgnToken = regexp.MustCompile(`(?m)\{[^}]*\}|;[^\r\n]*|^%[^\r\n]*|\[(?:"(?:\\.|[^"\\])*"|[^\]"])*\]|[()]|[^\s{}();\[\]]+`)

func lastMainlineToken(pgn string) string {
	var last string
	depth := 0
	for _, span := range pgnToken.FindAllStringIndex(pgn, -1) {
		token := pgn[span[0]:span[1]]
		switch token[0] {
		case '(':
			depth++
		case ')':
			depth--
		case '{', ';', '%', '[':
		default:
			if depth == 0 {
				last = token
			}
		}
	}
	return last
}
