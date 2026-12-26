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
	if err != nil {
		return err
	}
	defer remove()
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
		if current == nil {
			previous = state.Media{}
			publish(state.Media{})
			return
		}
		m := read(ctx, current, previous)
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
				clear()
			}
		}
		refresh()
	}
	update()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-sessions:
			update()
		case <-changed:
			refresh()
		case cmd := <-p.commands:
			cmd.reply <- control(cmd.ctx, current, cmd.name)
		}
	}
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
	for i := uint32(0); i < n; i++ {
		var item *object
		if err = list.call(6, uintptr(i), uintptr(unsafe.Pointer(&item))); err != nil {
			continue
		}
		if isSpotify(item.str(6)) {
			return item, nil
		}
		item.release()
	}
	return nil, nil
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
func read(parent context.Context, s *object, previous state.Media) state.Media {
	m := state.Media{Available: true, Playback: "unknown"}
	if info, err := s.get(9); err == nil {
		var status uint32
		if info.call(7, uintptr(unsafe.Pointer(&status))) == nil && status <= 5 {
			m.Playback = [...]string{"closed", "opened", "changing", "stopped", "playing", "paused"}[status]
		}
		info.release()
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	props, err := await[*object](ctx, s, 7, propertiesReady)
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
