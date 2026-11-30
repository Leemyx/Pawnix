package intelligence

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

func localComparison(tb testing.TB) (*Detector, []Source) {
	tb.Helper()
	sf, pa, lc := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH"), os.Getenv("CHESS_NEXUS_TEST_PATRICIA"), os.Getenv("CHESS_NEXUS_TEST_LC0")
	lw, mw := os.Getenv("CHESS_NEXUS_TEST_LC0_WEIGHTS"), os.Getenv("CHESS_NEXUS_TEST_MAIA_DIR")
	if sf == "" || pa == "" || lc == "" || lw == "" || mw == "" {
		tb.Skip("local Stockfish, Patricia, Lc0 and Maia files required")
	}
	s := engine.DefaultConfig()
	s.Path, s.Threads, s.Hash = sf, 2, 64
	stockfish := engine.New(s)
	tb.Cleanup(stockfish.Close)
	p := engine.DefaultPatriciaConfig()
	p.Path, p.Threads = pa, 1
	patricia := engine.NewPatricia(p, true)
	tb.Cleanup(patricia.Close)
	l := engine.DefaultLc0Config()
	l.Path, l.Weights, l.Threads = lc, lw, 1
	lc0 := engine.NewLc0(l, true)
	tb.Cleanup(lc0.Close)
	m := engine.DefaultMaiaConfig()
	m.Path, m.Weights = lc, filepath.Join(mw, "maia-1500.pb.gz")
	maia := engine.NewMaia(m, true)
	tb.Cleanup(maia.Close)
	opts := DefaultOptions()
	opts.ProbeDepth, opts.VerifyDepth = 6, 10
	opts.ProbeMS, opts.VerifyMS = 800, 2000
	d, err := NewDetector(stockfish, opts)
	if err != nil {
		tb.Fatal(err)
	}
	return d, []Source{{"Patricia", patricia}, {"Lc0", lc0}, {"Maia", maia}}
}

func TestRealMultiEngineConsensus(t *testing.T) {
	d, sources := localComparison(t)
	fen := chess.StartingPosition().String()
	p := StyleProfile{Style: StyleHumanLike, LossBudgetCP: 100}
	output, err := d.Compare(t.Context(), fen, p, sources)
	if err != nil || len(output.Sources) != 4 || len(output.Unavailable) > 0 || len(output.Moves) < 1 || output.Best == nil {
		t.Fatalf("incomplete comparison: %+v %v", output, err)
	}
	for _, move := range output.Moves {
		if !move.Verified || move.Depth != output.Best.Depth || move.SAN == "" || (move.LossCP != nil && *move.LossCP > 100) {
			t.Fatalf("invalid verified line: %+v", move)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := d.Compare(ctx, fen, p, sources); err == nil {
		t.Fatal("canceled comparison completed")
	}
}

func BenchmarkLocalConsensus(b *testing.B) {
	d, sources := localComparison(b)
	profile := StyleProfile{Style: StylePositional, LossBudgetCP: 60}
	initial := chess.StartingPosition().String()
	ctx := b.Context()
	warmStart := time.Now()
	if _, err := d.Compare(ctx, initial, profile, sources); err != nil {
		b.Fatal(err)
	}
	cold := time.Since(warmStart)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := d.Compare(ctx, initial, profile, sources); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(cold.Microseconds())/1000, "cold-ms")
}
