package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"
)

type Status struct {
	Kind     string   `json:"kind"`
	Message  string   `json:"message"`
	Path     string   `json:"path"`
	Name     string   `json:"name"`
	Revision int      `json:"revision"`
	Config   Config   `json:"config"`
	Profiles []Config `json:"profiles"`
}

type Analysis struct {
	incomplete bool
	State      string `json:"state"`
	Lines      []Line `json:"lines"`
	Cached     bool   `json:"cached"`
	Message    string `json:"message"`
}

type job struct {
	Analysis
	id     int
	ctx    context.Context
	cancel context.CancelFunc
	fen    string
	black  bool
	count  int
	roots  string
	config Config
	done   chan struct{}
}

func (j *job) resolve(result Analysis) {
	j.Analysis = result
	select {
	case <-j.done:
	default:
		close(j.done)
	}
	j.cancel()
}

func (j *job) supersede() {
	select {
	case <-j.done:
	default:
		j.resolve(Analysis{State: "canceled"})
	}
}

type binary struct {
	network        networkFile
	weights        string
	gpu            bool
	path, name     string
	modified, size int64
}

type cacheKey struct {
	binary binary
	config Config
	fen    string
	count  int
	roots  string
}

const cacheLimit = 256

// Only the worker owns the UCI process and cache. The bridge can replace a job
// or read an immutable snapshot without waiting on engine I/O.
type Manager struct {
	mu       sync.Mutex
	status   Status
	current  *job
	nextID   int
	ctx      context.Context
	cancel   context.CancelFunc
	settings context.Context
	reset    context.CancelFunc
	wake     chan struct{}
	done     chan struct{}
	command  func(string) *exec.Cmd
	adapter  uciAdapter
	release  chan chan struct{}
}

func New(config Config) *Manager { return newManager(config, engineCommand) }

func newManager(config Config, command func(string) *exec.Cmd) *Manager {
	return newUCIManager(config, command, stockfishUCI, true)
}

func newUCIManager(config Config, command func(string) *exec.Cmd, adapter uciAdapter, enabled bool) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{ctx: ctx, cancel: cancel, wake: make(chan struct{}, 1), done: make(chan struct{}), command: command, adapter: adapter,
		release: make(chan chan struct{})}
	m.ConfigureEnabled(config, enabled)
	go m.work()
	return m
}

func (m *Manager) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func (m *Manager) Configure(config Config) Status {
	return m.ConfigureEnabled(config, true)
}

func (m *Manager) ConfigureEnabled(config Config, enabled bool) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.reset != nil {
		m.reset()
	}
	if m.current != nil {
		m.current.supersede()
	}
	m.current = nil
	m.settings, m.reset = context.WithCancel(m.ctx)
	kind := "disabled"
	if enabled {
		kind = "checking"
	}
	m.status = Status{Kind: kind, Revision: m.status.Revision + 1, Config: config, Profiles: m.adapter.profiles()}
	m.signal()
	return m.status
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) Start(fen string, legalMoves, revision int) (int, error) {
	j, err := m.start(Search{FEN: fen, LegalMoves: legalMoves}, revision)
	if err != nil {
		return 0, err
	}
	return j.id, nil
}

func (m *Manager) Analyze(ctx context.Context, search Search) (Analysis, error) {
	if err := ctx.Err(); err != nil {
		return Analysis{}, err
	}
	j, err := m.start(search, m.Status().Revision)
	if err != nil {
		return Analysis{}, err
	}
	select {
	case <-ctx.Done():
		m.Stop(j.id, true)
		return Analysis{}, ctx.Err()
	case <-m.ctx.Done():
		return Analysis{}, m.ctx.Err()
	case <-j.done:
	}
	if err := ctx.Err(); err != nil {
		return Analysis{}, err
	}
	m.mu.Lock()
	result := j.Analysis
	m.mu.Unlock()
	if result.incomplete {
		return result, ErrIncompleteSearch
	}
	switch result.State {
	case "complete":
		result.Lines = slices.Clone(result.Lines)
		for i := range result.Lines {
			result.Lines[i].Moves = slices.Clone(result.Lines[i].Moves)
		}
		return result, nil
	case "canceled":
		return Analysis{}, context.Canceled
	default:
		return result, fmt.Errorf("%s search %s: %s", m.adapter.label, result.State, result.Message)
	}
}

func (m *Manager) start(search Search, revision int) (*job, error) {
	black, err := validateFEN(search.FEN)
	if err != nil {
		return nil, err
	}
	if search.LegalMoves < 1 || search.LegalMoves > 256 {
		return nil, errors.New("position analysis requires legal moves")
	}
	position, err := search.positionCommand()
	if err != nil {
		return nil, err
	}
	roots, err := search.roots()
	if err != nil {
		return nil, err
	}
	if roots != "" && !m.adapter.rootMoves {
		return nil, fmt.Errorf("%s does not support restricted root searches", m.adapter.label)
	}
	if search.Depth < 0 || search.Depth > 40 || search.Lines < 0 || search.Lines > 5 ||
		(search.TimeMS != 0 && (search.TimeMS < 250 || search.TimeMS > 120000)) {
		return nil, errors.New("search limits are outside the supported ranges")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.ctx.Err(); err != nil {
		return nil, err
	}
	if revision != m.status.Revision {
		return nil, fmt.Errorf("%s settings changed. Start analysis again.", m.adapter.label)
	}
	if m.status.Kind == "disabled" {
		return nil, fmt.Errorf("%s is disabled in Settings", m.adapter.label)
	}
	if m.current != nil {
		m.current.supersede()
	}
	config := m.status.Config
	if search.Depth != 0 {
		config.Depth = search.Depth
	}
	if search.TimeMS != 0 {
		config.TimeMS = search.TimeMS
	}
	if search.Lines != 0 {
		config.MultiPV = search.Lines
	}
	count := min(search.LegalMoves, config.MultiPV)
	if roots != "" {
		count = min(count, len(search.RootMoves))
	}
	m.nextID++
	ctx, cancel := context.WithCancel(m.settings)
	m.current = &job{Analysis: Analysis{State: "queued"}, id: m.nextID, ctx: ctx, cancel: cancel,
		fen: position, black: black, count: count, roots: roots, config: config, done: make(chan struct{})}
	m.signal()
	return m.current, nil
}

func (m *Manager) Result(id int) Analysis {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == nil || m.current.id != id {
		return Analysis{State: "canceled"}
	}
	return m.current.Analysis
}

func (m *Manager) Stop(id int, discard bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j := m.current
	if j == nil || j.id != id {
		return
	}
	j.cancel()
	if discard {
		j.resolve(Analysis{State: "canceled"})
		return
	}
	switch j.State {
	case "queued", "complete":
		result := j.Analysis
		result.State = "stopped"
		j.resolve(result)
	case "running":
		j.State = "stopping"
	}
}

func (m *Manager) Close() {
	m.cancel()
	<-m.done
}

// ReleaseGPU waits for any canceled search to drain and frees the process's
// device memory before the local coach requests its model.
func (m *Manager) ReleaseGPU(ctx context.Context) error {
	backend := m.Status().Config.Backend
	if backend != "cuda-auto" && backend != "onnx-dml" {
		return nil
	}
	done := make(chan struct{})
	select {
	case <-m.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case m.release <- done:
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *Manager) work() {
	defer close(m.done)
	var p *process
	defer func() {
		if p != nil {
			p.close()
		}
	}()
	var checked int
	var file binary
	cache := make(map[cacheKey][]Line, cacheLimit)
	order := make([]cacheKey, 0, cacheLimit)
	for m.ctx.Err() == nil {
		var exited <-chan struct{}
		var idleGPU <-chan time.Time
		if p != nil {
			exited = p.done
			if file.gpu {
				idleGPU = time.After(5 * time.Second)
			}
		}
		select {
		case <-m.ctx.Done():
			return
		case released := <-m.release:
			if p != nil && file.gpu {
				p.close()
				p = nil
			}
			close(released)
			continue
		case <-idleGPU:
			p.close()
			p = nil
			continue
		case <-exited:
			p.close()
			p = nil
			m.setStatus(checked, file, fmt.Errorf("%s exited. Start analysis to reconnect.", m.adapter.label))
			continue
		case <-m.wake:
		}

		m.mu.Lock()
		revision, config, settings := m.status.Revision, m.status.Config, m.settings
		disabled := m.status.Kind == "disabled"
		j := m.current
		if j != nil && j.State == "queued" {
			j.State = "running"
		} else {
			j = nil
		}
		m.mu.Unlock()

		refresh := revision != checked
		if refresh {
			if p != nil {
				p.close()
				p = nil
			}
			checked = revision
		}
		if disabled || (!refresh && j == nil) {
			continue
		}
		if p != nil && m.adapter.network {
			weights := m.networkPath(config, file.path)
			network, err := identifyNetwork(weights)
			if err != nil || weights != file.weights || network != file.network {
				p.close()
				p = nil
			}
		}
		if p == nil {
			var err error
			p, file, err = m.connect(settings, config)
			m.setStatus(revision, file, err)
			if err != nil {
				m.finish(j, nil, false, err)
				continue
			}
		}
		if j == nil || j.ctx.Err() != nil {
			m.finish(j, nil, false, nil)
			continue
		}

		count := j.count
		if p.prediction || !p.options["MultiPV"] {
			count = 1
		}
		key := cacheKey{binary: file, config: j.config, fen: j.fen, count: count, roots: j.roots}
		if lines, ok := cache[key]; ok {
			m.finish(j, lines, true, nil)
			continue
		}
		lines, err := p.search(j.ctx, settings, j.fen, j.black, count, j.config, j.roots, func(lines []Line) {
			m.mu.Lock()
			if m.current == j && j.State == "running" {
				j.Lines = lines
			}
			m.mu.Unlock()
		})
		if err != nil && !errors.Is(err, ErrIncompleteSearch) {
			p.close()
			p = nil
			if !errors.Is(err, context.Canceled) {
				m.setStatus(revision, file, err)
			}
		}
		if m.finish(j, lines, false, err) {
			if len(order) == cacheLimit {
				delete(cache, order[0])
				copy(order, order[1:])
				order = order[:cacheLimit-1]
			}
			cache[key] = lines
			order = append(order, key)
		}
	}
}

func (m *Manager) connect(ctx context.Context, config Config) (*process, binary, error) {
	path, err := m.adapter.detect(config.Path)
	if err != nil {
		return nil, binary{path: config.Path}, err
	}
	file := binary{path: path}
	info, err := os.Stat(path)
	if err != nil {
		return nil, file, err
	}
	file.modified, file.size = info.ModTime().UnixNano(), info.Size()
	if m.adapter.network {
		file.gpu = config.Backend == "cuda-auto" || config.Backend == "onnx-dml"
		config.Weights = m.networkPath(config, path)
		file.weights = config.Weights
		if config.Weights == "" && m.adapter.prediction {
			return nil, file, fmt.Errorf("Maia model %d was not found. Choose its weights in Settings.", config.Rating)
		}
		file.network, err = identifyNetwork(config.Weights)
		if err != nil {
			return nil, file, err
		}
	}
	p, err := openProcess(ctx, m.command(path), m.adapter, config)
	if err == nil {
		file.name = p.name
		if m.adapter.prediction {
			file.name = fmt.Sprintf("Maia %d · %s", config.Rating, p.name)
		}
	}
	return p, file, err
}

func (m *Manager) networkPath(config Config, executable string) string {
	if config.Weights != "" {
		return config.Weights
	}
	if m.adapter.prediction {
		return maiaWeights(executable, config.Rating)
	}
	return bundledWeights(executable)
}

func (m *Manager) setStatus(revision int, file binary, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.status.Revision != revision {
		return
	}
	m.status.Kind, m.status.Message = "ready", ""
	m.status.Path, m.status.Name = file.path, file.name
	if err != nil {
		m.status.Kind, m.status.Message = "error", m.message(err)
		if errors.Is(err, errMissing) {
			m.status.Kind = "missing"
			m.status.Message = fmt.Sprintf("%s was not found. Choose its executable in Settings.", m.adapter.label)
		}
	}
}

func (m *Manager) message(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Sprintf("%s timed out. %v", m.adapter.label, err)
	}
	return err.Error()
}

func (m *Manager) finish(j *job, lines []Line, cached bool, err error) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j == nil || m.current != j || j.State == "canceled" {
		return false
	}
	switch {
	case j.State == "stopping":
		result := Analysis{State: "stopped", Lines: lines}
		if err != nil && !errors.Is(err, context.Canceled) {
			result.Message = m.message(err)
		}
		j.resolve(result)
	case err != nil:
		j.resolve(Analysis{State: "error", Message: m.message(err), incomplete: errors.Is(err, ErrIncompleteSearch)})
	default:
		j.resolve(Analysis{State: "complete", Lines: lines, Cached: cached})
		return !cached
	}
	return false
}
