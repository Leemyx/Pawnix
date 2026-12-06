package engine

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const initial = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func TestStockfishPerformancePresetsAndLegacySettings(t *testing.T) {
	battery, balanced, maximum := Profiles()[0], DefaultConfig(), Profiles()[2]
	if battery.Profile != "Battery Saver" || battery.Threads != 1 || battery.Depth >= balanced.Depth ||
		battery.TimeMS >= balanced.TimeMS || battery.MultiPV != 1 {
		t.Fatalf("unexpected Battery Saver defaults: %+v", battery)
	}
	if balanced.Profile != "Balanced" || maximum.Profile != "Maximum Performance" ||
		maximum.Depth <= balanced.Depth || maximum.TimeMS <= balanced.TimeMS {
		t.Fatalf("unexpected Balanced or Maximum Performance defaults: %+v, %+v", balanced, maximum)
	}
	for legacy, profile := range map[string]string{"Quick": battery.Profile, "Deep": maximum.Profile} {
		saved := Config{Profile: legacy, Threads: 2, Hash: 64, Depth: 14, MultiPV: 2, TimeMS: 2500}
		got, err := ValidateConfig(saved)
		saved.Profile = profile
		if err != nil || got != saved {
			t.Fatalf("validate legacy %s = %+v, %v, want %+v", legacy, got, err, saved)
		}
	}
}

func TestDetectionAndValidation(t *testing.T) {
	dir := t.TempDir()
	name := "stockfish"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for _, configured := range []string{"", path} {
		if got, err := detect(configured); got != path || err != nil {
			t.Fatalf("detect(%q) = %q, %v", configured, got, err)
		}
	}
	if _, err := detect(filepath.Join(dir, "absent")); err == nil {
		t.Fatal("missing manual executable was accepted")
	}
	for _, preset := range Profiles() {
		if _, err := ValidateConfig(preset); err != nil {
			t.Fatal(err)
		}
	}
	config := DefaultConfig()
	config.Path = name
	if _, err := ValidateConfig(config); err == nil {
		t.Fatal("relative path was accepted")
	}
	config.Path, config.Threads = "", 500
	if _, err := ValidateConfig(config); err == nil {
		t.Fatal("unbounded thread count was accepted")
	}
	if black, err := validateFEN(initial); err != nil || black {
		t.Fatalf("starting FEN: black = %t, error = %v", black, err)
	}
	blackFEN := strings.Replace(initial, " w ", " b ", 1)
	if black, err := validateFEN(blackFEN); err != nil || !black {
		t.Fatalf("Black FEN: black = %t, error = %v", black, err)
	}
	for _, fen := range []string{initial + "\nquit", "9/8/8/8/8/8/8/8 b - - 0 1", strings.Replace(initial, "/8/", "/7/", 1)} {
		if _, err := validateFEN(fen); err == nil {
			t.Fatalf("accepted malformed FEN %q", fen)
		}
	}
}

func TestScoresAndCoherentVariations(t *testing.T) {
	for _, test := range []struct {
		black bool
		input string
		score Score
	}{
		{false, "cp -86", Score{Kind: "cp", Value: -86}},
		{true, "cp -86", Score{Kind: "cp", Value: 86}},
		{true, "mate 2", Score{Kind: "mate", Value: -2}},
		{true, "mate -3", Score{Kind: "mate", Value: 3}},
	} {
		line, ok := parseInfo("info depth 8 score "+test.input+" nodes 20 pv e7e8n", test.black)
		if !ok || line.Score != test.score || line.Moves[0] != "e7e8n" {
			t.Fatalf("%+v: result %+v", test, line)
		}
	}
	for _, input := range []string{
		"info depth 8 score cp 100 lowerbound nodes 10 pv e2e4",
		"info depth 8 score cp 100 upperbound nodes 10 pv e2e4",
		"info depth 8 score cp 1 pv 0000",
		"info depth x multipv 1 score mate 3 pv e2e4",
		"info string depth 8 score cp 100 pv e2e4",
	} {
		if _, ok := parseInfo(input, false); ok {
			t.Fatalf("accepted %q", input)
		}
	}
	publications := 0
	v := variations{count: 2, publish: func([]Line) { publications++ }}
	v.add("info depth 5 multipv 1 score cp 21 pv e2e4")
	v.add("info depth 5 multipv 2 score cp 20 pv d2d4")
	v.add("info depth 6 multipv 1 score cp 22 pv d2d4")
	v.add("info depth 5 multipv 2 score cp 21 pv e2e4")
	v.add("info depth 6 multipv 2 score cp 21 pv d2d4")
	if publications != 1 || v.complete[0].Depth != 5 {
		t.Fatalf("published a mixed-depth or duplicate-root result: %+v", v.complete)
	}
}

// The test binary doubles as a scripted UCI subprocess for lifecycle tests.
func TestUCIProcess(t *testing.T) {
	if os.Getenv("CHESS_NEXUS_UCI_FIXTURE") != "1" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	options := map[string]string{}
	handshake, ready, newGame, mode := false, false, false, ""
	single := os.Getenv("CHESS_NEXUS_SINGLE_PV_FIXTURE") == "1"
	for scanner.Scan() {
		command := strings.Fields(scanner.Text())
		switch command[0] {
		case "uci":
			handshake = true
			if single {
				fmt.Println("id name Single-PV fixture")
			} else {
				name := os.Getenv("CHESS_NEXUS_UCI_FIXTURE_NAME")
				if name == "" {
					name = "Stockfish test fixture"
				}
				fmt.Println("id name " + name)
				for _, option := range []string{"Threads", "Hash", "MultiPV"} {
					fmt.Println("option name " + option + " type spin")
				}
			}
			fmt.Println("uciok")
		case "setoption":
			options[command[2]] = command[4]
			ready = false
		case "ucinewgame":
			ready, newGame = false, true
		case "isready":
			ready = true
			fmt.Println("readyok")
		case "position":
			mode = command[len(command)-2]
		case "go":
			if !handshake || !ready || !newGame || command[1] != "depth" || command[3] != "movetime" ||
				(!single && (options["Threads"] == "" || options["Hash"] == "" || options["MultiPV"] == "")) ||
				(single && len(options) > 0) {
				os.Exit(3)
			}
			if mode == "3" {
				os.Exit(4)
			}
			if mode == "4" {
				continue
			}
			roots := []string{"e2e4", "d2d4", "g1f3"}
			if len(command) > 5 {
				if command[5] != "searchmoves" {
					os.Exit(5)
				}
				roots = command[6:]
			}
			if single {
				roots = roots[:1]
			}
			for index, move := range roots {
				fmt.Printf("info depth 2 multipv %d score cp %d pv %s\n", index+1, 50-index, move)
			}
			if mode == "0" {
				fmt.Println("bestmove", roots[0])
			}
		case "stop":
			if mode != "5" {
				fmt.Println("bestmove e2e4")
			}
		case "quit":
			if mode == "5" {
				time.Sleep(10 * time.Second)
			}
			os.Exit(0)
		}
	}
	os.Exit(0)
}

func TestAdapterWithSinglePV(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := DefaultConfig()
	config.Path = path
	m := newUCIManager(config, func(path string) *exec.Cmd {
		cmd := exec.Command(path, "-test.run=^TestUCIProcess$")
		cmd.Env = append(os.Environ(), "CHESS_NEXUS_UCI_FIXTURE=1", "CHESS_NEXUS_SINGLE_PV_FIXTURE=1")
		return cmd
	}, uciAdapter{
		label:    "Single-PV",
		detect:   func(path string) (string, error) { return path, nil },
		matches:  func(name string) bool { return name == "Single-PV fixture" },
		profiles: Profiles,
	}, true)
	t.Cleanup(m.Close)
	result, err := m.Analyze(t.Context(), Search{FEN: initial, LegalMoves: 20})
	if err != nil || len(result.Lines) != 1 || result.Lines[0].Moves[0] != "e2e4" {
		t.Fatalf("single-PV analysis = %+v, %v", result, err)
	}
}

func TestTargetedAnalysisCacheAndCancellation(t *testing.T) {
	m := fixture(t)
	request := Search{FEN: initial, LegalMoves: 20, RootMoves: []string{"g1f3", "d2d4"}, Depth: 8}
	result, err := m.Analyze(t.Context(), request)
	if err != nil || result.Cached || len(result.Lines) != 2 || result.Lines[0].Moves[0] != "d2d4" {
		t.Fatalf("targeted analysis = %+v, %v", result, err)
	}
	result.Lines[0].Moves[0] = "e2e4"
	request.RootMoves = []string{"d2d4", "g1f3"}
	result, err = m.Analyze(t.Context(), request)
	if err != nil || !result.Cached || result.Lines[0].Moves[0] != "d2d4" {
		t.Fatalf("same roots in a different order = %+v, %v", result, err)
	}
	request.Depth++
	if result, err = m.Analyze(t.Context(), request); err != nil || result.Cached {
		t.Fatalf("different depth should search again = %+v, %v", result, err)
	}
	request.RootMoves = []string{"e2e4", "e2e4"}
	if _, err := m.Analyze(t.Context(), request); err == nil {
		t.Fatal("duplicate root move was accepted")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	held := strings.Replace(initial, "- 0 1", "- 1 1", 1)
	if _, err := m.Analyze(ctx, Search{FEN: held, LegalMoves: 20}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancel search = %v", err)
	}
	waitResult(t, m, analyze(t, m, initial, 20), "complete")
}

func fixture(t *testing.T) *Manager {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := Profiles()[0]
	config.Path, config.TimeMS, config.MultiPV = path, 250, 3
	m := newManager(config, func(path string) *exec.Cmd {
		cmd := exec.Command(path, "-test.run=^TestUCIProcess$")
		cmd.Env = append(os.Environ(), "CHESS_NEXUS_UCI_FIXTURE=1")
		return cmd
	})
	t.Cleanup(m.Close)
	await(t, func() bool { return m.Status().Kind == "ready" })
	return m
}

func await(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(12 * time.Second)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for Stockfish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func analyze(t *testing.T, m *Manager, fen string, legal int) int {
	t.Helper()
	id, err := m.Start(fen, legal, m.Status().Revision)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func waitResult(t *testing.T, m *Manager, id int, expected string) Analysis {
	t.Helper()
	var result Analysis
	await(t, func() bool {
		result = m.Result(id)
		switch result.State {
		case "queued", "running", "stopping":
			return false
		default:
			return true
		}
	})
	if result.State != expected {
		t.Fatalf("expected %s, got %+v", expected, result)
	}
	return result
}

func TestCanceledSearchFinishesReadyHandshake(t *testing.T) {
	reader, writer := io.Pipe()
	t.Cleanup(func() { reader.Close(); writer.Close() })
	settings, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(settings)
	defer cancel()
	lines := make(chan string, 1)
	p := process{stdin: writer, lines: lines}
	result := make(chan error, 1)
	go func() {
		_, err := p.search(ctx, settings, "position startpos", false, 1, Config{}, "", nil)
		writer.Close()
		result <- err
	}()
	scanner := bufio.NewScanner(reader)
	for _, want := range []string{"ucinewgame", "isready"} {
		if !scanner.Scan() || scanner.Text() != want {
			t.Fatalf("expected %q, got %q", want, scanner.Text())
		}
	}
	cancel()
	lines <- "readyok"
	if scanner.Scan() {
		t.Fatalf("canceled search sent %q", scanner.Text())
	}
	if err := <-result; err != nil {
		t.Fatalf("canceled job invalidated a ready process: %v", err)
	}
	if len(lines) != 0 {
		t.Fatal("readyok was left for the next job")
	}
}

func TestManagerCacheCancellationAndReplacement(t *testing.T) {
	m := fixture(t)
	first := waitResult(t, m, analyze(t, m, initial, 20), "complete")
	if first.Cached || len(first.Lines) != 3 {
		t.Fatalf("first search = %+v", first)
	}
	cached := waitResult(t, m, analyze(t, m, initial, 20), "complete")
	if !cached.Cached {
		t.Fatal("revisiting the same position missed the cache")
	}
	held := strings.Replace(initial, "- 0 1", "- 1 1", 1)
	id := analyze(t, m, held, 20)
	await(t, func() bool { return len(m.Result(id).Lines) == 3 })
	m.Stop(id, false)
	if result := waitResult(t, m, id, "stopped"); len(result.Lines) != 3 {
		t.Fatalf("stop lost a completed iteration: %+v", result)
	}
	id = analyze(t, m, held, 20)
	await(t, func() bool { return len(m.Result(id).Lines) == 3 })
	m.Stop(id, true)
	if result := waitResult(t, m, id, "canceled"); len(result.Lines) != 0 {
		t.Fatalf("cancel kept lines: %+v", result)
	}
	id = analyze(t, m, held, 20)
	await(t, func() bool { return len(m.Result(id).Lines) == 3 })
	next := analyze(t, m, initial, 20)
	waitResult(t, m, id, "canceled")
	waitResult(t, m, next, "complete")

	status := m.Status()
	config := status.Config
	config.Hash *= 2
	m.Configure(config)
	if _, err := m.Start(initial, 20, status.Revision); err == nil {
		t.Fatal("accepted a stale settings revision")
	}
	if result := waitResult(t, m, analyze(t, m, initial, 20), "complete"); result.Cached {
		t.Fatal("reused the cached result from different settings")
	}
}

func TestManagerRecoversFromCrashAndTimeout(t *testing.T) {
	m := fixture(t)
	for _, test := range []struct {
		counter string
		message string
	}{{"3", "exited"}, {"4", "timed out"}} {
		fen := strings.Replace(initial, "- 0 1", "- "+test.counter+" 1", 1)
		result := waitResult(t, m, analyze(t, m, fen, 20), "error")
		if !strings.Contains(result.Message, test.message) || m.Status().Kind != "error" || len(result.Lines) != 0 {
			t.Fatalf("failure was not reported cleanly: %+v, status %+v", result, m.Status())
		}
		waitResult(t, m, analyze(t, m, initial, 20), "complete")
	}
	fen := strings.Replace(initial, "- 0 1", "- 5 1", 1)
	id := analyze(t, m, fen, 20)
	await(t, func() bool { return len(m.Result(id).Lines) == 3 })
	m.Stop(id, false)
	result := waitResult(t, m, id, "stopped")
	if !strings.Contains(result.Message, "did not finish stopping") || len(result.Lines) != 3 {
		t.Fatalf("unresponsive stop = %+v", result)
	}
	waitResult(t, m, analyze(t, m, initial, 20), "complete")
}

func TestRealStockfish(t *testing.T) {
	path := os.Getenv("CHESS_NEXUS_TEST_STOCKFISH")
	if path == "" {
		t.Skip("set CHESS_NEXUS_TEST_STOCKFISH to run the real-engine test")
	}
	config := Profiles()[0]
	config.Path, config.Depth, config.MultiPV = path, 6, 3
	m := New(config)
	t.Cleanup(m.Close)
	await(t, func() bool { return m.Status().Kind != "checking" })
	if status := m.Status(); status.Kind != "ready" {
		t.Fatalf("Stockfish not ready: %+v", status)
	}
	result := waitResult(t, m, analyze(t, m, initial, 20), "complete")
	if len(result.Lines) != 3 || result.Lines[0].Depth != 6 || result.Lines[0].Score.Kind != "cp" {
		t.Fatalf("starting analysis: %+v", result)
	}
	targeted, err := m.Analyze(t.Context(), Search{FEN: initial, LegalMoves: 20, RootMoves: []string{"a2a3"}, Depth: 8})
	if err != nil || len(targeted.Lines) != 1 || targeted.Lines[0].Moves[0] != "a2a3" || targeted.Lines[0].Depth != 8 {
		t.Fatalf("real targeted search = %+v, %v", targeted, err)
	}
	for _, test := range []struct {
		fen, move string
		value     int
	}{
		{"7k/8/5KQ1/8/8/8/8/8 w - - 0 1", "g6g7", 1},
		{"8/8/8/8/8/5kq1/8/7K b - - 0 1", "g3g2", -1},
	} {
		result := waitResult(t, m, analyze(t, m, test.fen, 20), "complete")
		if line := result.Lines[0]; line.Score.Kind != "mate" || line.Score.Value != test.value || line.Moves[0] != test.move {
			t.Fatalf("mate in one for %s: %+v", test.fen, line)
		}
	}
	// This position has exactly one legal move. MultiPV must shrink to one.
	only := waitResult(t, m, analyze(t, m, "7k/8/6K1/8/8/8/8/7R b - - 0 1", 1), "complete")
	if len(only.Lines) != 1 || only.Lines[0].Moves[0] != "h8g8" {
		t.Fatalf("forced reply: %+v", only)
	}
}

func TestParseWDLNormalizesToWhite(t *testing.T) {
	const info = "info depth 15 multipv 1 score cp 40 wdl 110 860 30 pv e7e5"
	for _, test := range []struct {
		black            bool
		win, loss, value int
	}{{false, 110, 30, 40}, {true, 30, 110, -40}} {
		line, ok := parseInfo(info, test.black)
		if !ok || line.Score.WDL == nil || line.Score.Value != test.value ||
			*line.Score.WDL != (WDL{Win: test.win, Draw: 860, Loss: test.loss}) {
			t.Fatalf("black=%t: %+v", test.black, line)
		}
	}
	if _, ok := parseInfo("info depth 15 score cp 40 lowerbound wdl 110 860 30 pv e7e5", true); ok {
		t.Fatal("accepted a lower bound as an exact line")
	}
}
