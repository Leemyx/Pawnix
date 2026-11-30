package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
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
	State   string `json:"state"`
	Lines   []Line `json:"lines"`
	Cached  bool   `json:"cached"`
	Message string `json:"message"`
}

type job struct {
	Analysis
	id     int
	ctx    context.Context
	cancel context.CancelFunc
	fen    string
	black  bool
	count  int
}

type binary struct {
	path, name     string
	modified, size int64
}

type cacheKey struct {
	binary binary
	config Config
	fen    string
	count  int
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
}

func New(config Config) *Manager { return newManager(config, engineCommand) }

func newManager(config Config, command func(string) *exec.Cmd) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{ctx: ctx, cancel: cancel, wake: make(chan struct{}, 1), done: make(chan struct{}), command: command}
	m.Configure(config)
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
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.reset != nil {
		m.reset()
	}
	m.current = nil
	m.settings, m.reset = context.WithCancel(m.ctx)
	m.status = Status{Kind: "checking", Revision: m.status.Revision + 1, Config: config, Profiles: Profiles()}
	m.signal()
	return m.status
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) Start(fen string, legalMoves, revision int) (int, error) {
	black, err := validateFEN(fen)
	if err != nil {
		return 0, err
	}
	if legalMoves < 1 || legalMoves > 256 {
		return 0, errors.New("position analysis requires legal moves")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx.Err() != nil || revision != m.status.Revision {
		return 0, errors.New("Stockfish settings changed. Start analysis again.")
	}
	if m.current != nil {
		m.current.cancel()
	}
	m.nextID++
	ctx, cancel := context.WithCancel(m.settings)
	m.current = &job{Analysis: Analysis{State: "queued"}, id: m.nextID, ctx: ctx, cancel: cancel,
		fen: fen, black: black, count: min(legalMoves, m.status.Config.MultiPV)}
	m.signal()
	return m.nextID, nil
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
		j.Analysis = Analysis{State: "canceled"}
		return
	}
	switch j.State {
	case "queued", "complete":
		j.State = "stopped"
	case "running":
		j.State = "stopping"
	}
}

func (m *Manager) Close() {
	m.cancel()
	<-m.done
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
		if p != nil {
			exited = p.done
		}
		select {
		case <-m.ctx.Done():
			return
		case <-exited:
			p.close()
			p = nil
			m.setStatus(checked, file, errors.New("Stockfish exited. Start analysis to reconnect."))
			continue
		case <-m.wake:
		}

		m.mu.Lock()
		revision, config, settings := m.status.Revision, m.status.Config, m.settings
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
		if !refresh && j == nil {
			continue
		}
		if p == nil {
			var err error
			p, file, err = m.connect(settings, config.Path)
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

		key := cacheKey{binary: file, config: config, fen: j.fen, count: j.count}
		if lines, ok := cache[key]; ok {
			m.finish(j, lines, true, nil)
			continue
		}
		lines, err := p.search(j.ctx, j.fen, j.black, j.count, config, func(lines []Line) {
			m.mu.Lock()
			if m.current == j && j.State == "running" {
				j.Lines = lines
			}
			m.mu.Unlock()
		})
		if err != nil {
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

func (m *Manager) connect(ctx context.Context, configured string) (*process, binary, error) {
	path, err := detect(configured)
	if err != nil {
		return nil, binary{path: configured}, err
	}
	file := binary{path: path}
	info, err := os.Stat(path)
	if err != nil {
		return nil, file, err
	}
	file.modified, file.size = info.ModTime().UnixNano(), info.Size()
	p, err := openProcess(ctx, m.command(path))
	if err == nil {
		file.name = p.name
	}
	return p, file, err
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
		m.status.Kind, m.status.Message = "error", message(err)
		if errors.Is(err, errMissing) {
			m.status.Kind = "missing"
		}
	}
}

func message(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Sprintf("Stockfish timed out. %v", err)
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
		j.Analysis = Analysis{State: "stopped", Lines: lines}
		if err != nil && !errors.Is(err, context.Canceled) {
			j.Message = message(err)
		}
	case err != nil:
		j.Analysis = Analysis{State: "error", Message: message(err)}
	default:
		j.Analysis = Analysis{State: "complete", Lines: lines, Cached: cached}
		return !cached
	}
	return false
}
