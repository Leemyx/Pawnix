package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaiaRatingAndModelDiscovery(t *testing.T) {
	c := DefaultMaiaConfig()
	if _, err := ValidateMaiaConfig(c); err != nil {
		t.Fatal(err)
	}
	c.Rating = 1550
	if _, err := ValidateMaiaConfig(c); err == nil {
		t.Fatal("invalid rating accepted")
	}
	dir := t.TempDir()
	model := filepath.Join(dir, "maia-1900.pb.gz")
	if err := os.WriteFile(model, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	c = DefaultMaiaConfig()
	c.Weights = model
	if _, err := ValidateMaiaConfig(c); err == nil {
		t.Fatal("weights from a different rating accepted")
	}
	if got := maiaWeights(filepath.Join(dir, "lc0.exe"), 1900); got != model {
		t.Fatalf("model path = %q", got)
	}
	if got := maiaWeights(filepath.Join(dir, "lc0.exe"), 1500); got != "" {
		t.Fatalf("unexpected fallback = %q", got)
	}
}

func TestRealMaia(t *testing.T) {
	path, weights := os.Getenv("CHESS_NEXUS_TEST_LC0"), os.Getenv("CHESS_NEXUS_TEST_MAIA_DIR")
	if path == "" || weights == "" {
		t.Skip("local Lc0 and Maia models required")
	}
	c := DefaultMaiaConfig()
	c.Path = path
	m := NewMaia(c, false)
	defer m.Close()
	for _, rating := range []int{1100, 1500, 1900} {
		c.Rating, c.Weights = rating, filepath.Join(weights, maiaFileName(rating))
		m.ConfigureEnabled(c, true)
		req := Search{FEN: initial, LegalMoves: 20, Lines: 5, Depth: 10}
		result, err := m.Analyze(t.Context(), req)
		if err != nil || len(result.Lines) != 1 || len(result.Lines[0].Moves) != 1 || result.Cached {
			t.Fatalf("%d prediction: %+v %v", rating, result, err)
		}
		if !strings.HasPrefix(m.Status().Name, "Maia ") {
			t.Fatalf("unexpected status: %+v", m.Status())
		}
		result, err = m.Analyze(t.Context(), req)
		if err != nil || !result.Cached {
			t.Fatalf("%d cache: %+v %v", rating, result, err)
		}
	}
}
