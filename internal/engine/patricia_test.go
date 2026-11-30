package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/corentings/chess/v2"
)

func TestPatriciaDiscovery(t *testing.T) {
	dir := t.TempDir()
	name := "patricia_v3"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	file := filepath.Join(dir, name)
	if err := os.WriteFile(file, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for _, configured := range []string{"", file} {
		if got, err := detectPatricia(configured); got != file || err != nil {
			t.Fatalf("detectPatricia(%q) = %q, %v", configured, got, err)
		}
	}
	for _, config := range patriciaProfiles() {
		if _, err := ValidatePatriciaConfig(config); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPatriciaEnableDisableAndUnsupportedRoots(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := DefaultPatriciaConfig()
	config.Path = path
	m := newUCIManager(config, func(path string) *exec.Cmd {
		cmd := exec.Command(path, "-test.run=^TestUCIProcess$")
		cmd.Env = append(os.Environ(), "CHESS_NEXUS_UCI_FIXTURE=1", "CHESS_NEXUS_UCI_FIXTURE_NAME=Patricia fixture")
		return cmd
	}, patriciaUCI, false)
	t.Cleanup(m.Close)
	if status := m.Status(); status.Kind != "disabled" {
		t.Fatalf("initial status = %+v", status)
	}
	if _, err := m.Start(initial, 20, m.Status().Revision); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("disabled search error = %v", err)
	}
	m.ConfigureEnabled(config, true)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if status := m.Status(); status.Kind != "ready" {
		t.Fatalf("enabled status = %+v", status)
	}
	if _, err := m.Analyze(t.Context(), Search{FEN: initial, LegalMoves: 20, RootMoves: []string{"a2a3"}}); err == nil || !strings.Contains(err.Error(), "restricted root searches") {
		t.Fatalf("unsupported restriction error = %v", err)
	}
	held := strings.Replace(initial, "- 0 1", "- 1 1", 1)
	id := analyze(t, m, held, 20)
	await(t, func() bool { return len(m.Result(id).Lines) == 3 })
	m.ConfigureEnabled(config, false)
	waitResult(t, m, id, "canceled")
	if status := m.Status(); status.Kind != "disabled" {
		t.Fatalf("disabled status = %+v", status)
	}
	config.Path = filepath.Join(t.TempDir(), "absent-engine.exe")
	m.ConfigureEnabled(config, true)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if status := m.Status(); status.Kind != "error" || !strings.Contains(status.Message, "Patricia") {
		t.Fatalf("missing path status = %+v", status)
	}
}

func TestRealPatricia(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_PATRICIA")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_PATRICIA to run the real-engine test")
	}
	config := DefaultPatriciaConfig()
	config.Path, config.Threads, config.Depth = path, 1, 7
	m := NewPatricia(config, true)
	t.Cleanup(m.Close)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if status := m.Status(); status.Kind != "ready" || !strings.HasPrefix(status.Name, "Patricia") {
		t.Fatalf("Patricia status = %+v", status)
	}
	request := Search{FEN: initial, LegalMoves: 20}
	first, err := m.Analyze(t.Context(), request)
	if err != nil || len(first.Lines) != 3 || first.Lines[0].Score.Kind != "cp" || first.Lines[0].Depth != 7 {
		t.Fatalf("Patricia candidates = %+v, %v", first, err)
	}
	uci := chess.UCINotation{}
	for _, line := range first.Lines {
		pos := chess.StartingPosition()
		for _, name := range line.Moves {
			legal := false
			for move := range pos.ValidMovesIter {
				if uci.Encode(pos, &move) == name {
					pos = pos.Update(&move)
					legal = true
					break
				}
			}
			if !legal {
				t.Fatalf("Patricia returned illegal move %s in line %v", name, line.Moves)
			}
		}
	}
	repeat, err := m.Analyze(t.Context(), request)
	if err != nil || !repeat.Cached {
		t.Fatalf("Patricia cache = %+v, %v", repeat, err)
	}
	const blackMate = "8/8/8/8/8/5kq1/8/7K b - - 0 1"
	mate, err := m.Analyze(t.Context(), Search{FEN: blackMate, LegalMoves: 20, Lines: 1})
	if err != nil || len(mate.Lines) != 1 || mate.Lines[0].Score != (Score{Kind: "mate", Value: -1}) ||
		mate.Lines[0].Moves[0] != "g3g2" {
		t.Fatalf("Patricia mate perspective = %+v, %v", mate, err)
	}
}
