// Package macros owns the active registry and bounded, cancellable dispatch.
package macros

import (
	"context"
	"errors"
	"log/slog"
	"macrodeck/internal/config"
	"macrodeck/internal/state"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrUnknown = errors.New("unknown ID")
	ErrBusy    = errors.New("busy")
	ErrStopped = errors.New("stopping")
)

type Runner interface {
	Run(context.Context, config.Action) error
}
type Player interface {
	Control(context.Context, string) error
}
type Home interface {
	Run(context.Context, []string) error
}
type Reporter interface{ Result(state.Result) }
type job struct {
	cancel context.CancelFunc
	run    uint64
}
type Engine struct {
	mu      sync.Mutex
	active  map[string]job
	next    uint64
	workers int
	live    bool
	timeout time.Duration
	actions map[string]config.Action
	runner  Runner
	player  Player
	home    Home
	options *config.Home
	report  Reporter
	wg      sync.WaitGroup
	ctx     context.Context
	stop    context.CancelFunc
}

func New(d config.Deck, r Runner, p Player, s Reporter) *Engine {
	ctx, stop := context.WithCancel(context.Background())
	e := &Engine{ctx: ctx, stop: stop, workers: d.Workers, timeout: time.Duration(d.Timeout) * time.Millisecond, live: d.Live, actions: map[string]config.Action{}, active: map[string]job{}, runner: r, player: p, report: s}
	e.configure(d)
	return e
}
func (e *Engine) UseHome(h Home) { e.mu.Lock(); defer e.mu.Unlock(); e.home = h }
func (e *Engine) configure(d config.Deck) {
	e.actions = make(map[string]config.Action, len(d.Macros))
	for _, m := range d.Macros {
		e.actions[m.ID] = m.Action
	}
	e.options = d.Home
	e.live = d.Live
	e.timeout = time.Duration(d.Timeout) * time.Millisecond
	e.workers = d.Workers
}

// Publish only after a successful durable save and between actions.
func (e *Engine) Update(d config.Deck, persist func() error, publish func()) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.active) > 0 {
		return ErrBusy
	}
	if err := persist(); err != nil {
		return err
	}
	e.configure(d)
	publish()
	return nil
}
func (e *Engine) Start(id string) (uint64, error) {
	return e.start(id, "")
}
func (e *Engine) StartHome(command string) (uint64, error) {
	if config.ValidateCommand(command, true) != nil {
		return 0, ErrUnknown
	}
	entity, _, _ := strings.Cut(command, "/")
	if entity == "preset" {
		entity = command
	}
	return e.start("home:"+entity, command)
}
func (e *Engine) start(id, command string) (uint64, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	a, ok := e.actions[id]
	if command != "" {
		a = config.Action{Type: config.HomeAction, Value: command}
		ok = true
	}
	media := id == "media:previous" || id == "media:toggle" || id == "media:next"
	if !ok && !media {
		return 0, ErrUnknown
	}
	if a.Type == config.HomeAction && (e.options == nil || !e.options.Enabled || e.home == nil) {
		return 0, ErrUnknown
	}
	if e.ctx.Err() != nil {
		return 0, ErrStopped
	}
	if _, exists := e.active[id]; exists || len(e.active) >= e.workers {
		return 0, ErrBusy
	}
	e.next++
	run := e.next
	deadline := e.timeout
	// The existing double-press automation waits up to 15 seconds for the lamp.
	if a.Type == config.HomeAction {
		deadline = max(deadline, 25*time.Second)
	}
	ctx, cancel := context.WithTimeout(e.ctx, deadline)
	e.active[id] = job{cancel, run}
	e.wg.Add(1)
	e.report.Result(state.Result{ID: id, Run: run, Status: "running"})
	go e.execute(ctx, cancel, id, run, a, media)
	return run, nil
}
func (e *Engine) execute(ctx context.Context, cancel context.CancelFunc, id string, run uint64, a config.Action, media bool) {
	defer e.wg.Done()
	defer cancel()
	defer func() { e.mu.Lock(); delete(e.active, id); e.mu.Unlock() }()
	result := state.Result{ID: id, Run: run, Status: "simulated"}
	if !e.live {
		e.report.Result(result)
		return
	}
	// Win32 launch calls cannot be interrupted. Report the deadline promptly,
	// retaining the slot until the outstanding call actually returns.
	done := make(chan error, 1)
	go func() {
		if err := ctx.Err(); err != nil {
			done <- err
			return
		}
		if a.Type == config.HomeAction {
			steps := []string{a.Value}
			if strings.HasPrefix(a.Value, "preset/") {
				n, _ := strconv.Atoi(a.Value[7:])
				steps = e.options.Presets[n].Steps
			}
			done <- e.home.Run(ctx, steps)
		} else if media {
			done <- e.player.Control(ctx, id[6:])
		} else {
			done <- e.runner.Run(ctx, a)
		}
	}()
	var err error
	var wait bool
	select {
	case err = <-done:
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	case <-ctx.Done():
		err = ctx.Err()
		wait = true
	}
	result.Status = "success"
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		result.Status = "timeout"
		result.Message = "Timed out"
	case errors.Is(err, context.Canceled):
		result.Status = "cancelled"
	case err != nil:
		result.Status = "failed"
		result.Message = "Action failed"
		if a.Type == config.Text {
			result.Message = "Check text field"
		}
		slog.Warn("action failed", "id", id, "run", run, "reason", err)
	}
	e.report.Result(result)
	if wait {
		<-done
	}
}
func (e *Engine) Cancel(id string, run uint64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	j, ok := e.active[id]
	if ok && j.run == run {
		j.cancel()
		return true
	}
	return false
}
func (e *Engine) Shutdown(ctx context.Context) error {
	e.mu.Lock()
	e.stop()
	e.mu.Unlock()
	stopped := make(chan struct{})
	go func() { e.wg.Wait(); close(stopped) }()
	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
