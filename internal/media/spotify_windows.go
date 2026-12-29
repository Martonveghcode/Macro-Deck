package media

import (
	"context"
	"errors"
	"log/slog"
	"macrodeck/internal/state"
	native "macrodeck/internal/windows"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

var ErrUnavailable = errors.New("Spotify session unavailable")

type command struct {
	ctx   context.Context
	name  string
	reply chan error
}
type Player struct {
	commands chan command
	done     chan struct{}
}

func New() *Player { return &Player{commands: make(chan command), done: make(chan struct{})} }
func (p *Player) Control(ctx context.Context, name string) error {
	cmd := command{ctx, name, make(chan error, 1)}
	select {
	case p.commands <- cmd:
	case <-p.done:
		return ErrUnavailable
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-cmd.reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (p *Player) Done() <-chan struct{} { return p.done }

// All objects are acquired, consumed and released on the same MTA thread.
func (p *Player) Run(ctx context.Context, publish func(state.Media)) error {
	defer close(p.done)
	return p.run(ctx, publish)
}
func (p *Player) RunOnDemand(ctx context.Context, store *state.Store) error {
	defer close(p.done)
	for {
		select {
		case <-ctx.Done():
			return nil
		case cmd := <-p.commands:
			cmd.reply <- ErrUnavailable
		case demand := <-store.MediaDemand():
			if demand.Err() != nil {
				continue
			}
			active, cancel := context.WithCancel(demand)
			stop := context.AfterFunc(ctx, cancel)
			err := p.run(active, func(m state.Media) {
				if active.Err() == nil {
					store.Media(m)
				}
			})
			stop()
			cancel()
			if err != nil {
				return err
			}
		}
	}
}
func (p *Player) run(ctx context.Context, publish func(state.Media)) error {
	var filter windowFilter
	send := func(m state.Media) {
		if filter.accept(m.Open, time.Now()) {
			publish(m)
		}
	}
	for {
		err := p.monitor(ctx, send)
		if ctx.Err() != nil {
			return nil
		}
		slog.Warn("Restarting Windows media monitor", "error", err)
		send(windowMedia())
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Second):
		}
	}
}
func (p *Player) monitor(ctx context.Context, publish func(state.Media)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := roInit.Call(1)
	if err := check(hr); err != nil {
		return err
	}
	defer roUninit.Call()
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	manager, err := request(startup)
	cancel()
	if err != nil {
		return err
	}
	defer manager.release()
	sessions := make(chan struct{}, 1)
	changed := make(chan struct{}, 1)
	remove, err := manager.subscribe(10, sessionsChanged, sessions)
	if err == nil {
		defer remove()
	} else {
		slog.Warn("Polling media sessions", "error", err)
	}
	var current *object
	var detach func()
	clear := func() {
		if detach != nil {
			detach()
			detach = nil
		}
		current.release()
		current = nil
	}
	defer clear()
	var previous state.Media
	refresh := func() {
		m := windowMedia()
		if m.Open && current != nil {
			track := read(ctx, current, previous)
			if track.Playback != "closed" {
				if track.Title == "" {
					track.Title, track.Artist = m.Title, m.Artist
				}
				m = track
			}
		}
		previous = m
		publish(m)
	}
	update := func() {
		clear()
		current, err = find(manager)
		if err != nil {
			slog.Warn("enumerating media sessions", "error", err)
		}
		if current != nil {
			detach, err = listen(current, changed)
			if err != nil {
				slog.Warn("binding media events", "error", err)
			}
		}
		refresh()
	}
	update()
	// Windows can miss events after startup, sleep, or a Spotify restart.
	tick := time.NewTicker(4 * time.Second)
	defer tick.Stop()
	checks := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			checks++
			if !previous.Open || !previous.Available || checks%5 == 0 {
				// Even when the first missing window was suppressed by
				// the transition filter, it still needs a confirming sample.
				if previous.Open || windowMedia().Open {
					update()
				} else {
					publish(state.Media{})
				}
			} else {
				refresh()
			}
		case <-sessions:
			update()
		case <-changed:
			refresh()
		case cmd := <-p.commands:
			if !windowMedia().Open {
				cmd.reply <- ErrUnavailable
				continue
			}
			if current == nil {
				update()
			}
			cmd.reply <- control(cmd.ctx, current, cmd.name)
		}
	}
}

// Ignore brief missing window captions during song transitions and session resets.
type windowFilter struct {
	open    bool
	missing time.Time
}

func (f *windowFilter) accept(open bool, now time.Time) bool {
	if !open && f.open {
		if f.missing.IsZero() {
			f.missing = now
		}
		if now.Sub(f.missing) < 3*time.Second {
			return false
		}
	}
	f.open = open
	f.missing = time.Time{}
	return true
}
func isSpotify(id string) bool {
	id = strings.ToLower(id)
	return id == "spotify" || id == "spotify.exe" || strings.HasSuffix(id, "\\spotify.exe") || strings.HasPrefix(id, "spotifyab.spotifymusic_") && strings.HasSuffix(id, "!spotify")
}
func find(manager *object) (*object, error) {
	list, err := manager.get(7)
	if err != nil {
		return nil, err
	}
	defer list.release()
	var n uint32
	if err = list.call(7, uintptr(unsafe.Pointer(&n))); err != nil {
		return nil, err
	}
	// A recently closed instance may coexist with a new session.
	var best *object
	rank := 0
	for i := uint32(0); i < n; i++ {
		var item *object
		if err = list.call(6, uintptr(i), uintptr(unsafe.Pointer(&item))); err != nil {
			continue
		}
		if isSpotify(item.str(6)) {
			score := 1
			switch playback(item) {
			case "closed":
				score = 0
			case "paused":
				score = 2
			case "playing":
				score = 3
			}
			if score > rank {
				best.release()
				best, rank = item, score
				if score == 3 {
					break
				}
				continue
			}
		}
		item.release()
	}
	return best, nil
}
func listen(s *object, ch chan struct{}) (func(), error) {
	playback, err := s.subscribe(27, playbackChanged, ch)
	if err != nil {
		return nil, err
	}
	metadata, err := s.subscribe(29, propertiesChanged, ch)
	if err != nil {
		playback()
		return nil, err
	}
	return func() { metadata(); playback() }, nil
}
func playback(s *object) string {
	if info, err := s.get(9); err == nil {
		defer info.release()
		var status uint32
		if info.call(7, uintptr(unsafe.Pointer(&status))) == nil && status <= 5 {
			return [...]string{"closed", "opened", "changing", "stopped", "playing", "paused"}[status]
		}
	}
	return "unknown"
}
func read(parent context.Context, s *object, previous state.Media) state.Media {
	m := state.Media{Open: true, Available: true, Playback: playback(s)}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	props, err := await[*object](ctx, s, 7, propertiesReady)
	if err != nil && previous.Available {
		m.Title, m.Artist, m.Artwork = previous.Title, previous.Artist, previous.Artwork
	}
	if err == nil && props != nil {
		m.Title = props.str(6)
		m.Artist = props.str(9)
		if previous.Title == m.Title && previous.Artist == m.Artist && previous.Artwork != "" {
			m.Artwork = previous.Artwork
		} else {
			m.Artwork = artwork(ctx, props)
		}
		props.release()
	}
	return m
}
func control(ctx context.Context, s *object, name string) error {
	if s == nil {
		return ErrUnavailable
	}
	if !native.Interactive() {
		return errors.New("desktop locked")
	}
	slot := map[string]int{"previous": 17, "next": 16, "toggle": 20}[name]
	if slot == 0 {
		return errors.New("unsupported media action")
	}
	ok, err := await[uint8](ctx, s, slot, boolReady)
	if err != nil {
		return err
	}
	if ok == 0 {
		return errors.New("Spotify rejected control")
	}
	return nil
}
