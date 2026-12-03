package intelligence

import (
	"slices"
	"strings"
	"testing"

	"github.com/corentings/chess/v2"
)

func TestBackRankMateRequiresMateAndOwnBlockedEscapes(t *testing.T) {
	for _, fixture := range []struct {
		fen, move string
		want      bool
	}{
		{"6k1/5ppp/8/8/8/8/8/K3R3 w - - 0 1", "e1e8", true},
		{"k3r3/8/8/8/8/8/5PPP/6K1 b - - 0 1", "e8e1", true},
		{"6k1/5pp1/8/8/8/8/8/K3R3 w - - 0 1", "e1e8", false},
		{"r5k1/5ppp/8/8/8/8/8/1K2R3 w - - 0 1", "e1e8", false},
	} {
		setup, err := chess.FEN(fixture.fen)
		if err != nil {
			t.Fatal(err)
		}
		pos := chess.NewGame(setup).Position()
		move, ok := legalMove(pos, fixture.move)
		if !ok {
			t.Fatalf("invalid fixture move %s in %s", fixture.move, fixture.fen)
		}
		_, evidence := tacticalEvidence(pos, move, pos.Update(&move), StyleEvidence{Check: true})
		if slices.Contains(evidence, backRankMateNote) != fixture.want {
			t.Fatalf("evidence for %s in %s = %v, want back-rank mate %t", fixture.move, fixture.fen, evidence, fixture.want)
		}
	}
}

func TestDiscoveredAttackRequiresNewLineFromUnmovedPiece(t *testing.T) {
	for _, fixture := range []struct {
		fen, move string
		want      bool
	}{
		{"q6k/8/8/8/8/N7/8/R5K1 w - - 0 1", "a3b5", true},
		{"q6k/8/8/8/8/1N6/8/R5K1 w - - 0 1", "b3c5", false},
		{"q6k/8/8/8/8/1R6/8/6K1 w - - 0 1", "b3a3", false},
	} {
		setup, err := chess.FEN(fixture.fen)
		if err != nil {
			t.Fatal(err)
		}
		pos := chess.NewGame(setup).Position()
		move, ok := legalMove(pos, fixture.move)
		if !ok {
			t.Fatalf("invalid fixture move %s in %s", fixture.move, fixture.fen)
		}
		_, evidence := tacticalEvidence(pos, move, pos.Update(&move), StyleEvidence{})
		hasAttack := slices.ContainsFunc(evidence, func(note string) bool {
			return strings.HasPrefix(note, "Discovered attack geometry:") && strings.Contains(note, "queen on a8")
		})
		if hasAttack != fixture.want {
			t.Fatalf("evidence for %s in %s = %v, want discovered attack %t", fixture.move, fixture.fen, evidence, fixture.want)
		}
	}
}

func TestPlayedEvidenceIdentifiesPinSquares(t *testing.T) {
	const fen = "5k2/4n3/8/8/8/8/1B6/K7 w - - 0 1"
	review := Review{Played: &Candidate{UCI: "b2a3", lineMoves: []string{"b2a3"}}}
	want := "Line pin to the king: the piece on e7 cannot leave the line from a3 without exposing its king on f8 to check."
	if notes := review.PlayedEvidence(fen); !slices.Contains(notes, want) {
		t.Fatalf("played evidence = %v, want %q", notes, want)
	}
	review.Played.UCI = "b2c3"
	review.Played.lineMoves = []string{"b2c3"}
	if notes := review.PlayedEvidence(fen); slices.ContainsFunc(notes, func(note string) bool {
		return strings.HasPrefix(note, kingPinPrefix)
	}) {
		t.Fatalf("unrelated bishop move produced pin evidence: %v", notes)
	}
}

func TestSkewerCaptureEvidenceRequiresEveryLegalReply(t *testing.T) {
	review := Review{Played: &Candidate{UCI: "a1e1", lineMoves: []string{"a1e1"}}}
	for _, fixture := range []struct {
		fen  string
		want bool
	}{
		{"8/4q3/8/4k3/8/8/8/R6K w - - 0 1", true},
		{"8/4q3/6b1/4k3/8/8/8/R6K w - - 0 1", false},
	} {
		notes := review.PlayedEvidence(fixture.fen)
		if !slices.Contains(notes, "Skewer geometry") {
			t.Fatalf("missing geometry in %s: %v", fixture.fen, notes)
		}
		if hasCapture := slices.ContainsFunc(notes, func(note string) bool {
			return strings.HasPrefix(note, skewerCapturePrefix)
		}); hasCapture != fixture.want {
			t.Fatalf("skewer capture in %s = %t, want %t: %v", fixture.fen, hasCapture, fixture.want, notes)
		}
	}
}
