package intelligence

import (
	"os"
	"slices"
	"strings"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

const opera = `1. e4 e5 2. Nf3 d6 3. d4 Bg4 4. dxe5 Bxf3 5. Qxf3 dxe5 6. Bc4 Nf6 7. Qb3 Qe7 8. Nc3 c6 9. Bg5 b5 10. Nxb5 cxb5 11. Bxb5+ Nbd7 12. O-O-O Rd8 13. Rxd7 Rxd7 14. Rd1 Qe6 15. Bxd7+ Nxd7
16. Qb8+ Nxb8 17. Rd8# 1-0`

func TestGradeBothPerspectivesAndDefensiveResource(t *testing.T) {
	first := Candidate{UCI: "first", Score: engine.Score{Kind: "cp", Value: -90}, Depth: 20}
	opts := DefaultOptions()
	for _, test := range []struct {
		score int
		want  Class
	}{{-80, Excellent}, {-70, Excellent}, {-50, Good}, {-10, Inaccuracy}, {35, Mistake}, {160, Blunder}} {
		second := Candidate{UCI: "second", Score: engine.Score{Kind: "cp", Value: test.score}, Depth: 20}
		result := grade(chess.Black, []Candidate{first, second}, second.UCI, opts)
		if result.Class != test.want || result.LossCP == nil || *result.LossCP != test.score+90 {
			t.Fatalf("Black score %d classified as %+v, want %s", test.score, result, test.want)
		}
	}
	onlyDefense := Candidate{UCI: "defense", Score: engine.Score{Kind: "cp", Value: 5}, Depth: 20}
	loses := Candidate{UCI: "loses", Score: engine.Score{Kind: "mate", Value: -3}, Depth: 20}
	got := grade(chess.White, []Candidate{onlyDefense, loses}, onlyDefense.UCI, opts)
	if got.Class != Great || !got.DefensiveResource {
		t.Fatalf("exceptional defensive resource = %+v", got)
	}
	got = grade(chess.White, []Candidate{onlyDefense, loses}, loses.UCI, opts)
	if got.Class != Blunder || got.LossCP != nil {
		t.Fatalf("losing mate = %+v", got)
	}
	wins := Candidate{UCI: "wins", Score: engine.Score{Kind: "mate", Value: 2}, Depth: 20}
	previous := ExpectedPoints{Loss: .10}
	got = gradeWithPrior(chess.White, []Candidate{wins, onlyDefense}, onlyDefense.UCI, opts, &previous)
	if got.Class != MissedOpportunity || got.LossCP != nil {
		t.Fatalf("missed mate = %+v", got)
	}
	worse := Candidate{UCI: "worse", Score: engine.Score{Kind: "cp", Value: 200}, Depth: 20}
	blackMate := Candidate{UCI: "wins", Score: engine.Score{Kind: "mate", Value: -2}, Depth: 20}
	got = grade(chess.Black, []Candidate{blackMate, worse}, worse.UCI, opts)
	if got.Class != Blunder || got.LossCP != nil {
		t.Fatalf("missed mate with a clear disadvantage for Black = %+v", got)
	}
}

func TestGradePreservedWinningAdvantage(t *testing.T) {
	for _, test := range []struct {
		name       string
		best, move int
		want       Class
	}{
		{"clear advantage retained", 1011, 879, Excellent},
		{"below clear advantage", 631, 499, Good},
		{"large loss despite advantage", 900, 600, Inaccuracy},
		{"win surrendered without prior evidence", 600, 0, Blunder},
		{"defensible position after losing the edge without prior evidence", 600, -160, Blunder},
		{"winning position becomes clearly worse", 600, -175, Blunder},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, color := range []chess.Color{chess.White, chess.Black} {
				candidates := []Candidate{
					{UCI: "best", Score: engine.Score{Kind: "cp", Value: relative(color, engine.Score{Value: test.best})}, Depth: 20},
					{UCI: "played", Score: engine.Score{Kind: "cp", Value: relative(color, engine.Score{Value: test.move})}, Depth: 20},
				}
				result := grade(color, candidates, "played", DefaultOptions())
				if result.Class != test.want || result.LossCP == nil || *result.LossCP != test.best-test.move {
					t.Fatalf("%s: grade = %+v, want %s with raw loss %d", color, result, test.want, test.best-test.move)
				}
			}
		})
	}
}

func TestOrdinaryExchangeAndUnsoundSacrifice(t *testing.T) {
	d := Detector{options: DefaultOptions()}
	setup, err := chess.FEN("r6k/1b6/8/8/8/8/8/R5K1 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	pos := chess.NewGame(setup).Position()
	move, ok := legalMove(pos, "a1a8")
	if !ok || len(d.offers(pos, move)) > 0 {
		t.Fatal("an equal rook exchange qualified as a sacrifice")
	}
	sound := Candidate{UCI: "sound", Score: engine.Score{Kind: "cp", Value: 10}}
	unsound := Candidate{UCI: "unsound", Score: engine.Score{Kind: "cp", Value: -150}}
	if d.competitive(chess.White, []Candidate{sound, unsound}, &unsound) {
		t.Fatal("an objectively unsound move passed the quality filter")
	}
	if _, err := d.ReviewCompletedGameMove(t.Context(), "1. e4 e5 *", 0); err == nil {
		t.Fatal("accepted an unfinished game")
	}
}

func TestStockfishBrilliance(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to verify historical positions")
	}
	config := engine.Profiles()[0]
	config.Path = path
	config.Threads = 1
	manager := engine.New(config)
	t.Cleanup(manager.Close)
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 8, 12
	detector, err := NewDetector(manager, opts)
	if err != nil {
		t.Fatal(err)
	}
	review, err := detector.ReviewCompletedGameMove(t.Context(), opera, 30)
	if err != nil {
		t.Fatal(err)
	}
	if review.Class != Brilliant || review.Played == nil || review.Played.SAN != "Qb8+" ||
		review.Played.Brilliance < 70 || review.Played.Verification == nil ||
		review.Played.Verification.Acceptance.SAN != "Nxb8" || review.Played.Verification.Compensation != "forced mate" {
		load, _ := chess.PGN(strings.NewReader(opera))
		pos := chess.NewGame(load).Positions()[30]
		candidates, _ := detector.search(t.Context(), pos, nil, 3, true)
		t.Logf("deep unrestricted candidates: %+v", candidates)
		t.Fatalf("Opera Game classification = %+v, played = %+v", review, review.Played)
	}
	missed := strings.Split(opera, "16. Qb8+")[0] + "16. Qxe6+ 0-1"
	exercise, err := detector.ExerciseFromGame(t.Context(), missed, "w", StyleBrilliant, nil, 100)
	if err != nil || exercise == nil || exercise.Ply != 30 || exercise.Solution != "b3b8" {
		t.Fatalf("training exercise = %+v, %v", exercise, err)
	}
	review, err = detector.ReviewCompletedGameMove(t.Context(), missed, 30)
	if err != nil || !review.MissedSacrifice || review.Exercise == nil || review.Exercise.Solution != "b3b8" {
		t.Fatalf("missed opportunity = %+v, %v", review, err)
	}
	for _, played := range []string{"e2e4", "d2d4", "c2c4"} {
		review, err = detector.ReviewPosition(t.Context(), chess.StartingPosition().String(), played)
		if err != nil || review.Exceptional != nil || (review.Class != Book && review.Class != Best && review.Class != Excellent && review.Class != Good) {
			t.Fatalf("normal opening move %s = %+v, %v", played, review, err)
		}
	}
	evidence := &Sacrifice{}
	acceptances := []string{"e2e4", "d2d4"}
	err = detector.verifyRejection(t.Context(), chess.StartingPosition(), acceptances, evidence)
	if err != nil || evidence.Rejection == nil || evidence.RejectionsAvailable != 18 || evidence.RejectionsChecked != 16 ||
		evidence.Rejection.UCI == acceptances[0] || evidence.Rejection.UCI == acceptances[1] {
		t.Fatalf("bounded rejection search = %+v, %v", evidence, err)
	}
	const backRank = "6k1/5ppp/8/8/8/8/8/K3R3 w - - 0 1"
	review, err = detector.ReviewPosition(t.Context(), backRank, "e1e8")
	if err != nil || !slices.Contains(review.PlayedEvidence(backRank), backRankMateNote) {
		t.Fatalf("back-rank review = %+v, %v", review, err)
	}
}
