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
	"slices"
	"strings"
	"time"
)

const handshakeTimeout = 8 * time.Second
const stopTimeout = 1500 * time.Millisecond

type uciAdapter struct {
	prediction bool
	network    bool
	label      string
	detect     func(string) (string, error)
	matches    func(string) bool
	required   []string
	profiles   func() []Config
	rootMoves  bool
}

var stockfishUCI = uciAdapter{
	label:     "Stockfish",
	detect:    detect,
	matches:   func(name string) bool { return strings.HasPrefix(strings.ToLower(name), "stockfish") },
	required:  []string{"Threads", "Hash", "MultiPV"},
	profiles:  Profiles,
	rootMoves: true,
}

type process struct {
	prediction bool
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	stdout     *os.File
	lines      chan string
	done       chan struct{}
	stopRead   chan struct{}
	name       string
	threads    int
	hash       int
	multiPV    int
	label      string
	options    map[string]bool
}

func openProcess(ctx context.Context, cmd *exec.Cmd, adapter uciAdapter, config Config) (*process, error) {
	hideConsole(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, output, err := os.Pipe()
	if err != nil {
		stdin.Close()
		return nil, err
	}
	cmd.Stdout = output
	err = cmd.Start()
	output.Close()
	if err != nil {
		stdin.Close()
		stdout.Close()
		return nil, fmt.Errorf("could not launch %s: %w", adapter.label, err)
	}
	p := &process{cmd: cmd, stdin: stdin, stdout: stdout, lines: make(chan string, 128),
		done: make(chan struct{}), stopRead: make(chan struct{}), label: adapter.label, prediction: adapter.prediction}
	go func() {
		defer close(p.lines)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			select {
			case p.lines <- scanner.Text():
			case <-p.stopRead:
				return
			}
		}
	}()
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()

	limit := handshakeTimeout
	if adapter.network && (config.Backend == "cuda-auto" || config.Backend == "onnx-dml") {
		limit = 20 * time.Second
	}
	setup, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	if err := p.initialize(setup, adapter, config); err != nil {
		p.close()
		return nil, fmt.Errorf("%s handshake: %w", adapter.label, err)
	}
	return p, nil
}

func engineCommand(path string) *exec.Cmd {
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	return cmd
}

// Only short, bounded commands are sent, with acknowledgements between
// batches. A blocked reader cannot fill the input pipe with queued searches.
func (p *process) send(command string) error {
	if _, err := io.WriteString(p.stdin, command+"\n"); err != nil {
		return fmt.Errorf("%s closed its command input", p.label)
	}
	return nil
}

func (p *process) next(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case line, ok := <-p.lines:
		if !ok {
			return "", fmt.Errorf("%s exited or closed its output", p.label)
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "info string CRITICAL ERROR") {
			return "", errors.New(line[len("info string "):])
		}
		return line, nil
	}
}

func (p *process) initialize(ctx context.Context, adapter uciAdapter, config Config) error {
	if err := p.send("uci"); err != nil {
		return err
	}
	p.options = make(map[string]bool)
	var backends []string
	for {
		line, err := p.next(ctx)
		if err != nil {
			return err
		}
		if line == "uciok" {
			break
		}
		if name, ok := strings.CutPrefix(line, "id name "); ok {
			p.name = name
		}
		if option, ok := strings.CutPrefix(line, "option name "); ok {
			name, details, _ := strings.Cut(option, " type ")
			p.options[name] = true
			if adapter.network && name == "Backend" {
				backends = strings.Split(details, " var ")[1:]
			}
		}
	}
	if !adapter.matches(p.name) {
		return fmt.Errorf("the executable did not identify itself as %s", adapter.label)
	}
	for _, option := range adapter.required {
		if !p.options[option] {
			return fmt.Errorf("%s did not advertise the required %s option", adapter.label, option)
		}
	}
	if adapter.network {
		if !slices.Contains(backends, config.Backend) {
			return fmt.Errorf("this Lc0 executable does not offer the %s backend", config.Backend)
		}
		if err := p.send("setoption name WeightsFile value " + config.Weights); err != nil {
			return err
		}
		if err := p.send("setoption name Backend value " + config.Backend); err != nil {
			return err
		}
	}
	if adapter.label == "Stockfish" && p.options["UCI_ShowWDL"] {
		if err := p.send("setoption name UCI_ShowWDL value true"); err != nil {
			return err
		}
	}
	if !adapter.network {
		if adapter.label == "Stockfish" && config.Tablebases != "" {
			if info, err := os.Stat(config.Tablebases); err != nil || !info.IsDir() {
				return errors.New("the Syzygy tablebase directory is unavailable")
			}
			if !p.options["SyzygyPath"] {
				return errors.New("this Stockfish build does not support Syzygy tablebases")
			}
			if err := p.send("setoption name SyzygyPath value " + config.Tablebases); err != nil {
				return err
			}
		}
		return p.ready(ctx)
	}
	// Lc0 acknowledges isready before loading its network. A bounded
	// first search verifies the model and selected runtime.
	if err := p.prepare(ctx, config, 1); err != nil {
		return err
	}
	if err := p.send("position startpos"); err != nil {
		return err
	}
	probe := "go depth 1"
	if p.prediction {
		probe = "go nodes 1"
	}
	if err := p.send(probe); err != nil {
		return err
	}
	for {
		line, err := p.next(ctx)
		if err != nil {
			return fmt.Errorf("could not verify the Lc0 network and %s backend: %w", config.Backend, err)
		}
		if move, ok := strings.CutPrefix(line, "bestmove "); ok {
			first, _, _ := strings.Cut(move, " ")
			if !uciMove.MatchString(first) {
				return errors.New("Lc0 did not return a move with the selected network")
			}
			return nil
		}
	}
}

func (p *process) ready(ctx context.Context) error {
	if err := p.send("isready"); err != nil {
		return err
	}
	for {
		line, err := p.next(ctx)
		if err != nil || line == "readyok" {
			return err
		}
	}
}

func (p *process) prepare(ctx context.Context, config Config, count int) error {
	setup, cancel := context.WithTimeout(ctx, handshakeTimeout)
	defer cancel()
	for _, setting := range []struct {
		name  string
		value int
		last  *int
	}{
		{"Threads", config.Threads, &p.threads},
		{"Hash", config.Hash, &p.hash},
		{"MultiPV", count, &p.multiPV},
	} {
		if p.options[setting.name] && setting.value != *setting.last {
			if err := p.send(fmt.Sprintf("setoption name %s value %d", setting.name, setting.value)); err != nil {
				return err
			}
			*setting.last = setting.value
		}
	}
	if err := p.send("ucinewgame"); err != nil {
		return err
	}
	return p.ready(setup)
}

func (p *process) search(ctx, settings context.Context, position string, black bool, count int, config Config, roots string, publish func([]Line)) ([]Line, error) {
	if ctx.Err() != nil {
		return nil, nil
	}
	// Once options and isready are sent, finish the bounded handshake before
	// the next job can use this process. Only a settings change can abandon it.
	if err := p.prepare(settings, config, count); err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, nil
	}
	if err := p.send(position); err != nil {
		return nil, err
	}
	command := fmt.Sprintf("go depth %d movetime %d", config.Depth, config.TimeMS)
	if p.prediction {
		command = "go nodes 1"
	}
	var allowed []string
	if roots != "" {
		command += " searchmoves " + roots
		allowed = strings.Fields(roots)
	}
	if err := p.send(command); err != nil {
		return nil, err
	}
	timeout, cancel := context.WithTimeout(ctx, time.Duration(config.TimeMS)*time.Millisecond+2*time.Second)
	defer cancel()
	collector := variations{count: count, black: black, allowed: allowed, publish: publish}
	err := p.collect(timeout, &collector)
	if errors.Is(err, context.Canceled) {
		if err := p.send("stop"); err != nil {
			return collector.complete, err
		}
		drain, cancel := context.WithTimeout(context.Background(), stopTimeout)
		defer cancel()
		if err := p.collect(drain, &collector); err != nil {
			return collector.complete, fmt.Errorf("%s did not finish stopping: %w", p.label, err)
		}
		return collector.complete, nil
	}
	if err == nil && len(collector.complete) == 0 {
		err = ErrIncompleteSearch
	}
	return collector.complete, err
}

func (p *process) collect(ctx context.Context, collector *variations) error {
	for {
		line, err := p.next(ctx)
		if err != nil {
			return err
		}
		if strings.HasPrefix(line, "bestmove ") {
			return nil
		}
		collector.add(line)
	}
}

func (p *process) close() {
	_ = p.send("quit")
	close(p.stopRead)
	_ = p.stdout.Close()
	select {
	case <-p.done:
	case <-time.After(400 * time.Millisecond):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
}
