package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLc0Settings(t *testing.T) {
	c := DefaultLc0Config()
	if _, err := ValidateLc0Config(c); err != nil {
		t.Fatal(err)
	}
	c.Backend = "random"
	if _, err := ValidateLc0Config(c); err == nil {
		t.Fatal("allowed a non-analysis backend")
	}
	c = DefaultLc0Config()
	c.Weights = "relative.pb.gz"
	if _, err := ValidateLc0Config(c); err == nil {
		t.Fatal("allowed relative weights")
	}
	if _, err := identifyNetwork(filepath.Join(t.TempDir(), "missing.pb.gz")); err == nil {
		t.Fatal("allowed missing weights")
	}
	m := NewLc0(DefaultLc0Config(), false)
	defer m.Close()
	if m.Status().Kind != "disabled" {
		t.Fatal("optional engine started by default")
	}
}

func TestRealLc0(t *testing.T) {
	path, weights := os.Getenv("CHESS_NEXUS_TEST_LC0"), os.Getenv("CHESS_NEXUS_TEST_LC0_WEIGHTS")
	if path == "" || weights == "" {
		t.Skip("real Lc0 executable and weights required")
	}
	c := DefaultLc0Config()
	c.Path, c.Weights, c.Threads = path, weights, 1
	m := NewLc0(c, true)
	defer m.Close()
	await(t, func() bool { return m.Status().Kind != "checking" })
	if s := m.Status(); s.Kind != "ready" {
		t.Fatalf("startup: %+v", s)
	}
	req := Search{FEN: initial, LegalMoves: 20, Depth: 5, Lines: 3, TimeMS: 3000}
	result, err := m.Analyze(t.Context(), req)
	if err != nil || len(result.Lines) != 3 {
		t.Fatalf("search: %+v %v", result, err)
	}
	result, err = m.Analyze(t.Context(), req)
	if err != nil || !result.Cached {
		t.Fatalf("cache: %+v %v", result, err)
	}
	c.Backend = "cuda-auto"
	m.ConfigureEnabled(c, true)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if s := m.Status(); s.Kind != "error" || !strings.Contains(s.Message, "backend") {
		t.Fatalf("unsupported backend: %+v", s)
	}
	c.Backend, c.Weights = "blas", filepath.Join(t.TempDir(), "missing.pb.gz")
	m.ConfigureEnabled(c, true)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if s := m.Status(); s.Kind != "error" || !strings.Contains(s.Message, "weights") {
		t.Fatalf("missing network: %+v", s)
	}
	c.Weights = filepath.Join(t.TempDir(), "invalid.pb.gz")
	if err := os.WriteFile(c.Weights, []byte("invalid weights"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.ConfigureEnabled(c, true)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if s := m.Status(); s.Kind != "error" {
		t.Fatalf("invalid network: %+v", s)
	}
}

func TestRealLc0DirectML(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_LC0_DML")
	weights := os.Getenv("CHESS_NEXUS_TEST_LC0_WEIGHTS")
	if path == "" || weights == "" {
		t.Skip("DirectML executable and weights required")
	}
	c := DefaultLc0Config()
	c.Path, c.Weights, c.Backend = path, weights, "onnx-dml"
	m := NewLc0(c, true)
	defer m.Close()
	result, err := m.Analyze(t.Context(), Search{FEN: initial, LegalMoves: 20, Depth: 4, TimeMS: 2500, Lines: 2})
	if err != nil || len(result.Lines) != 2 {
		t.Fatalf("DirectML search: %+v, %v", result, err)
	}
}

func TestBundledLc0Weights(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "lc0.exe")
	model := filepath.Join(dir, "default.pb.gz")
	if err := os.WriteFile(model, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := bundledWeights(executable); got != model {
		t.Fatalf("found %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "second.pb.gz"), []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := bundledWeights(executable); got != "" {
		t.Fatalf("ambiguous weights should require a choice: %q", got)
	}
}
