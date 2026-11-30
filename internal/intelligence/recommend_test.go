package intelligence

import (
	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
	"os"
	"testing"
)

func TestStyleQualityFilter(t *testing.T) {
	cp := func(value int) Candidate { return Candidate{Score: engine.Score{Kind: "cp", Value: value}} }
	mate := func(value int) Candidate { return Candidate{Score: engine.Score{Kind: "mate", Value: value}} }
	if allowedStyleMove(chess.White, cp(-110), cp(10), 150) ||
		allowedStyleMove(chess.Black, cp(-20), cp(-80), 50) ||
		allowedStyleMove(chess.Black, cp(-500), mate(-2), 150) ||
		!allowedStyleMove(chess.Black, mate(-2), mate(-2), 0) ||
		!allowedStyleMove(chess.White, cp(50), cp(80), 30) {
		t.Fatal("objective filter failed")
	}
	e := StyleEvidence{Check: true, MaterialOffer: true, MajorThreats: 2}
	if styleScore(StyleHyperAggressive, e) <= styleScore(StyleAggressive, e) ||
		styleScore(StyleDefensive, StyleEvidence{ReplySAN: "Qh2+", ReplyKingZoneAttacks: 3}) >= styleScore(StyleDefensive, StyleEvidence{}) {
		t.Fatal("style evidence did not affect ranking")
	}
}

func TestRealRecommendations(t *testing.T) {
	sf := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	pat := os.Getenv("CHESS_NEXUS_TEST_PATRICIA")
	if sf == "" || pat == "" {
		t.Skip("real engine paths required")
	}
	cfg := engine.DefaultConfig()
	cfg.Path, cfg.Threads = sf, 1
	stockfish := engine.New(cfg)
	defer stockfish.Close()
	cfg = engine.DefaultPatriciaConfig()
	cfg.Path, cfg.Threads, cfg.Depth = pat, 1, 7
	patricia := engine.NewPatricia(cfg, true)
	defer patricia.Close()
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 7, 10
	detector, err := NewDetector(stockfish, opts)
	if err != nil {
		t.Fatal(err)
	}
	fen := chess.StartingPosition().String()
	for _, style := range []Style{StyleBest, StyleAggressive, StyleHyperAggressive, StyleDefensive} {
		list, err := detector.Recommend(t.Context(), fen, style, 60, patricia)
		if err != nil || len(list) == 0 {
			t.Fatalf("%s: %+v %v", style, list, err)
		}
		for _, item := range list {
			if item.SAN == "" || len(item.Sources) == 0 || item.Score.Kind != "cp" || (style != StyleBest && *item.LossCP > 60) {
				t.Fatalf("%s invalid result %+v", style, item)
			}
		}
		if style == StyleDefensive && list[0].Evidence.ReplySAN == "" {
			t.Fatal("missing defensive reply")
		}
	}
}
