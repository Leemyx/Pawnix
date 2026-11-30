package intelligence

import (
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestAcceptableTrainingScore(t *testing.T) {
	for _, test := range []struct {
		name             string
		turn             chess.Color
		kind, bestKind   string
		value, bestValue int
		want             bool
	}{
		{"white near best", chess.White, "cp", "cp", 55, 100, true},
		{"black near best", chess.Black, "cp", "cp", -55, -100, true},
		{"outside budget", chess.White, "cp", "cp", 54, 100, false},
		{"loses clear advantage", chess.Black, "cp", "cp", -149, -160, false},
		{"loses stability", chess.White, "cp", "cp", -81, -78, false},
		{"retains mate", chess.Black, "mate", "mate", -3, -1, true},
		{"gives up mate", chess.Black, "cp", "mate", -700, -1, false},
		{"allows mate", chess.White, "mate", "cp", -12, -900, false},
		{"shortens losing mate", chess.White, "mate", "mate", -3, -4, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			answer := engine.Score{Kind: test.kind, Value: test.value}
			best := engine.Score{Kind: test.bestKind, Value: test.bestValue}
			if got := acceptableTrainingScore(test.turn, answer, best); got != test.want {
				t.Errorf("accepted = %t, want %t", got, test.want)
			}
		})
	}
}
