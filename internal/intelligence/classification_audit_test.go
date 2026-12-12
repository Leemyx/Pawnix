package intelligence

import (
	"context"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func TestWinPercentAndExperimentalWDL(t *testing.T) {
	for _, side := range []chess.Color{chess.White, chess.Black} {
		best := Candidate{UCI: "a", Depth: 18, Score: engine.Score{Kind: "cp", WDL: &engine.WDL{Draw: 1000}}}
		played := Candidate{UCI: "b", Depth: 18, Score: engine.Score{Kind: "cp", Value: -45, WDL: &engine.WDL{Draw: 500, Loss: 500}}}
		if side == chess.Black {
			played.Score.Value = 45
			played.Score.WDL.Win, played.Score.WDL.Loss = 500, 0
		}
		review := grade(side, []Candidate{best, played}, played.UCI, DefaultOptions())
		if review.Class != Good || review.ExpectedPoints.Loss != .25 || review.GradingModel != WinPercentModel {
			t.Fatalf("%s: raw WDL should be retained alongside the default grade: %+v", side, review)
		}
		want := .5 - 1/(1+math.Exp(.00368208*45))
		if math.Abs(review.WinChance.Loss-want) > 1e-12 {
			t.Fatalf("%s: chance loss %v, want %v", side, review.WinChance.Loss, want)
		}
		opts := DefaultOptions()
		opts.GradingModel = StockfishWDLModel
		experimental := grade(side, []Candidate{best, played}, played.UCI, opts)
		if experimental.Class != Blunder || *experimental.Accuracy != *review.Accuracy {
			t.Fatalf("%s: experimental WDL must leave Win%% accuracy unchanged: %+v", side, experimental)
		}
	}
}

func TestTerminalPositionOverridesEngineEstimate(t *testing.T) {
	fen := classificationFEN(t, "underpromotion-avoids-stalemate")[0]
	setup, err := chess.FEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	pos := chess.NewGame(setup).Position()
	detector, err := NewDetector(analysisFunc(func(_ context.Context, search engine.Search) (engine.Analysis, error) {
		return engine.Analysis{Lines: []engine.Line{
			{Rank: 1, Depth: search.Depth, Score: engine.Score{Kind: "cp", Value: 500,
				WDL: &engine.WDL{Win: 1000}}, PriorScore: &engine.Score{Kind: "cp", Value: 500}, Moves: []string{"c7c8q"}},
		}}, nil
	}), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	candidates, err := detector.search(t.Context(), pos, []string{"c7c8q"}, 1, false)
	if err != nil || candidates[0].Score.Kind != "draw" || detector.options.unstableScore(chess.White, candidates[0]) {
		t.Fatalf("stalemate retained the engine estimate: %+v, %v", candidates, err)
	}
}

func TestStockfishClassificationAudit(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH for the independent Stockfish comparison")
	}
	config := engine.Profiles()[0]
	config.Path, config.Threads = path, 1
	manager, independent := engine.New(config), engine.New(config)
	t.Cleanup(manager.Close)
	t.Cleanup(independent.Close)
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 6, 9
	detector, err := NewDetector(manager, opts)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	rng := rand.New(rand.NewPCG(431, 2026))
	type sample struct {
		pos  *chess.Position
		move string
	}
	corpus := make([]sample, 0, 300)
	for _, name := range []string{"a.tsv", "b.tsv", "c.tsv", "d.tsv", "e.tsv"} {
		raw, err := openingFiles.ReadFile("openingdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		rows := strings.Split(strings.TrimSpace(string(raw)), "\n")[1:]
		for i := 0; i < 25; i++ {
			fields := strings.SplitN(rows[i*len(rows)/25], "\t", 3)
			parse, err := chess.PGN(strings.NewReader(fields[2] + " *"))
			if err != nil {
				t.Fatal(err)
			}
			game := chess.NewGame(parse)
			ply := len(game.Moves()) - 1
			pos := game.Positions()[ply]
			corpus = append(corpus, sample{pos, uci.Encode(pos, game.Moves()[ply])})
		}
	}
	for i := 0; i < 34; i++ {
		pos := chess.StartingPosition()
		for ply := 0; ply <= 60; ply++ {
			moves := pos.ValidMovesUnsafe()
			if len(moves) == 0 {
				break
			}
			move := moves[rng.IntN(len(moves))]
			if ply == 8 || ply == 17 || ply == 30 || ply == 43 || ply == 60 {
				corpus = append(corpus, sample{pos, uci.Encode(pos, &move)})
			}
			pos = pos.Update(&move)
		}
	}
	load, err := chess.PGN(strings.NewReader(opera))
	if err != nil {
		t.Fatal(err)
	}
	game := chess.NewGame(load)
	for i, move := range game.Moves() {
		pos := game.Positions()[i]
		corpus = append(corpus, sample{pos, uci.Encode(pos, move)})
	}
	for _, fixture := range calibrationCases {
		pos := calibrationPosition(t, fixture)
		corpus = append(corpus, sample{pos, fixture.played})
	}
	for _, sanMove := range []string{"e4", "d4", "c4", "Nf3"} {
		game := chess.NewGame()
		if err := game.PushNotationMove(sanMove, san, nil); err != nil {
			t.Fatal(err)
		}
		pos := game.Position()
		review, err := detector.ReviewPosition(ctx, pos.String(), "b8c6")
		if err != nil || review.Opening == nil || review.WinChance == nil ||
			(review.Class == Book) != (review.WinChance.Loss <= .05) {
			t.Fatalf("after %s Nc6: grade %s, Win%% %+v, error %v", sanMove, review.Class, review.WinChance, err)
		}
	}
	counts := make(map[Class]int)
	seen := make(map[string]bool)
	compared, milder, harsher, referenceOnly, pawnixOnly, provisional := 0, 0, 0, 0, 0, 0
	var accuracyError float64
	var accuracyComparisons int
	rank := map[Class]int{Excellent: 1, Good: 2, Inaccuracy: 3, Mistake: 4, Blunder: 5}
	for _, row := range corpus {
		fen := row.pos.String()
		if seen[fen] {
			continue
		}
		seen[fen] = true
		review, err := detector.ReviewPosition(ctx, fen, row.move)
		if err != nil {
			t.Fatalf("%s %s: %v", fen, row.move, err)
		}
		counts[review.Class]++
		if review.Confidence == "provisional" {
			provisional++
		}
		if review.Played == nil || review.Played.UCI != row.move {
			t.Fatalf("lost legal played move at %s", fen)
		}
		if review.ExpectedPoints == nil {
			continue
		}
		if points := review.ExpectedPoints; points.Loss < 0 || points.Loss > 1 || points.Best < 0 || points.Best > 1 || points.Played < 0 || points.Played > 1 {
			t.Fatalf("invalid expected points at %s: %+v", fen, points)
		}
		request := engine.Search{FEN: fen, LegalMoves: len(row.pos.ValidMovesUnsafe()), Depth: 10, TimeMS: 1500, Lines: 1}
		best, err := independent.Analyze(ctx, request)
		if err != nil {
			t.Fatalf("independent best at %s: %v", fen, err)
		}
		request.RootMoves = []string{row.move}
		played, err := independent.Analyze(ctx, request)
		if err != nil {
			t.Fatalf("independent played at %s: %v", fen, err)
		}
		if best.Lines[0].Moves[0] == row.move {
			played = best
		}
		if best.Lines[0].Depth == played.Lines[0].Depth {
			a, b := best.Lines[0].Score, played.Lines[0].Score
			if a.Kind == "cp" && b.Kind == "cp" && !a.Tablebase && !b.Tablebase {
				formula := func(value int) float64 { return 1 / (1 + math.Exp(-.00368208*float64(value))) }
				chance := max(0, formula(relative(row.pos.Turn(), a))-formula(relative(row.pos.Turn(), b)))
				severe := review.Confidence != "provisional" &&
					(review.ObjectiveClass == Mistake || review.ObjectiveClass == MissedOpportunity || review.ObjectiveClass == Blunder)
				if review.Accuracy != nil {
					accuracyError += math.Abs(*review.Accuracy - moveAccuracy(100*chance))
					accuracyComparisons++
				}
				if chance >= .10 && !severe {
					referenceOnly++
				} else if chance < .10 && severe {
					pawnixOnly++
				}
			}
			compared++
		}
		wdlGrade := rank[opts.pointThresholds().grade(review.ExpectedPoints.Loss)]
		winGrade := rank[opts.pointThresholds().grade(review.WinChance.Loss)]
		switch {
		case winGrade < wdlGrade:
			milder++
		case winGrade > wdlGrade:
			harsher++
		}
		if review.Accuracy == nil || math.Abs(*review.Accuracy-moveAccuracy(100*review.WinChance.Loss)) > 1e-12 {
			t.Fatalf("accuracy differs from same-root Win%% at %s", fen)
		}
	}
	if len(seen) < 250 || compared < 200 {
		t.Fatalf("insufficient coverage: %d distinct roots and %d independent comparisons", len(seen), compared)
	}
	t.Logf("%d distinct roots, %d independent comparisons, %d reference-only severe flags, %d Pawnix-only severe flags, %d milder and %d harsher Win%% threshold grades versus raw WDL, %d provisional, %.2f pp mean absolute accuracy difference across %d comparable centipawn cases, grades %v",
		len(seen), compared, referenceOnly, pawnixOnly, milder, harsher, provisional, accuracyError/float64(accuracyComparisons), accuracyComparisons, counts)
}
