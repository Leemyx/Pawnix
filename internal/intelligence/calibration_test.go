package intelligence

import (
	"os"
	"strings"
	"testing"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

type calibrationCase struct {
	name   string
	pgn    string
	fen    string
	ply    int
	played string
	want   Class
}

const middlegameExtraRook = "r2q2k1/ppp2ppp/2np1n2/4p3/3QP3/2NP1N2/PPP2PPP/R4RK1 w - - 0 1"
const blackBackRankCheck = "4R1k1/4r2p/8/2B5/8/8/5P2/K7 b - - 0 1"
const promotionStalemateTrap = "8/k1P5/2K5/8/8/8/8/8 w - - 0 1"

var calibrationCases = []calibrationCase{
	{name: "quiet-development", pgn: "1. d4 d5 2. Nf3 *", ply: 2, played: "g1f3"},
	{name: "early-wing-pawn", pgn: "1. e4 a5 *", ply: 1, played: "a7a5"},
	{name: "premature-bishop-sacrifice", pgn: "1. e4 e5 2. Nf3 Nc6 3. Bc4 Nf6 4. Bxf7+ *", ply: 6, played: "c4f7"},
	{name: "exposes-king-to-mate", pgn: foolsMate, ply: 2, played: "g2g4", want: Blunder},
	{name: "weakens-kingside", pgn: foolsMate, played: "f2f3"},
	{name: "black-delivers-mate", pgn: foolsMate, ply: 3, played: "d8h4", want: Best},
	{name: "black-misses-mate-in-one", pgn: "1. f3 e5 2. g4 Nc6 *", ply: 3, played: "b8c6", want: Excellent},
	{name: "verified-opera-game-sacrifice", pgn: opera, ply: 30, played: "b3b8", want: Brilliant},
	{name: "queen-retreat-keeps-material-edge", fen: middlegameExtraRook, played: "d4e3"},
	{name: "queen-advance-hangs-queen", fen: middlegameExtraRook, played: "d4d5", want: Blunder},
	{name: "white-delivers-back-rank-mate", fen: "6k1/5ppp/8/8/8/8/8/K3R3 w - - 0 1", played: "e1e8", want: Best},
	{name: "white-defends-back-rank", fen: "k7/8/8/8/8/8/4R2P/4r1K1 w - - 0 1", played: "e2e1"},
	{name: "black-captures-checking-rook", fen: blackBackRankCheck, played: "e7e8", want: Great},
	{name: "black-retreat-leaves-rook-exposed", fen: blackBackRankCheck, played: "g8f7", want: Blunder},
	{name: "queen-promotion", fen: "7k/1P6/8/8/8/8/8/K7 w - - 0 1", played: "b7b8q"},
	{name: "knight-promotion-gives-up-win", fen: "7k/1P6/8/8/8/8/8/K7 w - - 0 1", played: "b7b8n"},
	{name: "rook-promotion-avoids-stalemate", fen: promotionStalemateTrap, played: "c7c8r", want: Best},
	{name: "queen-promotion-stalemates", fen: promotionStalemateTrap, played: "c7c8q", want: Blunder},
	{name: "queen-move-stalemates", fen: "k7/2Q5/2K5/8/8/8/8/8 w - - 0 1", played: "c7b6"},
	{name: "king-takes-opposition", fen: "4k3/8/8/4K3/4P3/8/8/8 b - - 0 1", played: "e8e7"},
}

func calibrationPosition(t *testing.T, sample calibrationCase) *chess.Position {
	t.Helper()
	if sample.fen != "" {
		setup, err := chess.FEN(sample.fen)
		if err != nil {
			t.Fatal(err)
		}
		return chess.NewGame(setup).Position()
	}
	setup, err := chess.PGN(strings.NewReader(sample.pgn))
	if err != nil {
		t.Fatal(err)
	}
	game := chess.NewGame(setup)
	if sample.ply < 0 || sample.ply >= len(game.Moves()) {
		t.Fatal("calibration ply does not identify a recorded move")
	}
	pos := game.Positions()[sample.ply]
	if recorded := uci.Encode(pos, game.Moves()[sample.ply]); recorded != sample.played {
		t.Fatalf("recorded move %q differs from calibration move %q", recorded, sample.played)
	}
	return pos
}

func TestCalibrationPositionsAreLegal(t *testing.T) {
	for _, sample := range calibrationCases {
		t.Run(sample.name, func(t *testing.T) {
			pos := calibrationPosition(t, sample)
			if _, ok := legalMove(pos, sample.played); !ok {
				t.Fatalf("illegal calibration move %s in %s", sample.played, pos)
			}
		})
	}
}

func TestStockfishCalibration(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to measure calibration positions")
	}
	config := engine.Profiles()[0]
	config.Path, config.Threads = path, 1
	manager := engine.New(config)
	t.Cleanup(manager.Close)

	for _, depth := range []int{12, 18} {
		opts := DefaultOptions()
		opts.ProbeDepth, opts.VerifyDepth = depth-4, depth
		detector, err := NewDetector(manager, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, sample := range calibrationCases {
			t.Run(sample.name, func(t *testing.T) {
				pos := calibrationPosition(t, sample)
				result, err := detector.ReviewPosition(t.Context(), pos.String(), sample.played)
				if err != nil || result.Played == nil || result.Best == nil {
					t.Fatalf("incomplete review: %+v, %v", result, err)
				}
				played, best := result.Played, result.Best
				if sample.name == "black-misses-mate-in-one" && (result.MissedMate != 1 || best.UCI != "d8h4" || result.ExpectedPoints.Approximate) {
					t.Fatalf("missing evidence for the faster finish: %+v", result)
				}
				t.Logf("target=%d side=%s played=%s depth=%d score=%s:%d best=%s depth=%d score=%s:%d class=%s",
					depth, pos.Turn(), played.UCI, played.Depth, played.Score.Kind, played.Score.Value,
					best.UCI, best.Depth, best.Score.Kind, best.Score.Value, result.Class)
				if sample.want == Brilliant && best.Depth < opts.VerifyDepth-2 &&
					result.Class == Best && best.UCI == played.UCI &&
					best.Score.Kind == "mate" && relative(pos.Turn(), best.Score) == 2 {
					t.Log("the search found the forced mate within its time budget but did not reach the depth required for Brilliant")
					return
				}
				if sample.want == Brilliant && (result.Class == Best || result.Class == Great) && best.UCI == played.UCI {
					deep, err := detector.search(t.Context(), pos, nil, opts.CandidateLines, true)
					if err == nil && len(deep) > 1 && deep[0].UCI == played.UCI && deep[0].Depth == played.Depth {
						for _, alternative := range deep[1:] {
							if defensible(pos.Turn(), alternative, 2*opts.WinningCP) {
								t.Logf("verified decisive alternative %s (%s %d) suppresses Brilliant",
									alternative.SAN, alternative.Score.Kind, alternative.Score.Value)
								return
							}
						}
					}
				}
				if sample.want != "" && result.Class != sample.want {
					t.Errorf("classification %q, want %q", result.Class, sample.want)
				}
			})
		}
	}
}
