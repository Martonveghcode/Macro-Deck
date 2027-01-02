package server

import (
	"context"
	"macrodeck/internal/config"
	native "macrodeck/internal/windows"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

type devices struct {
	metrics                     native.Sampler
	audioMu, batteryMu, usageMu sync.Mutex
	batteries                   []native.Battery
	audio                       native.AudioState
	audioAt                     time.Time
	batteryAt, quotaAt, tokenAt time.Time
	limits                      allowance
	tokens                      int64
}

func (e *Editor) enabled(kind string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	has := func(d *config.Display) bool {
		if d == nil {
			return false
		}
		for _, w := range d.Widgets {
			if w.Kind == kind && !w.Hidden {
				return true
			}
		}
		return false
	}
	if has(e.deck.Display) {
		return true
	}
	for _, t := range e.deck.Tabs {
		if has(t.Display) {
			return true
		}
	}
	return false
}

func (e *Editor) deviceRoutes(m *http.ServeMux, remote bool) {
	m.HandleFunc("GET /api/device/{kind}", func(w http.ResponseWriter, r *http.Request) {
		kind := r.PathValue("kind")
		if remote && !e.enabled(kind) {
			http.NotFound(w, r)
			return
		}
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(20 * time.Second))
		switch kind {
		case "system":
			reply(w, 200, e.devices.metrics.Sample())
		case "mic", "volume":
			e.devices.audioMu.Lock()
			defer e.devices.audioMu.Unlock()
			// Mic and volume use the same pair of Windows audio endpoints.
			if time.Since(e.devices.audioAt) > 250*time.Millisecond {
				state, err := native.Audio("", 0)
				if err != nil {
					http.Error(w, "Audio unavailable", 503)
					return
				}
				e.devices.audio, e.devices.audioAt = state, time.Now()
			}
			reply(w, 200, e.devices.audio)
		case "battery":
			d := &e.devices
			d.batteryMu.Lock()
			defer d.batteryMu.Unlock()
			if time.Since(d.batteryAt) > 30*time.Second {
				d.batteries = native.Batteries()
				d.batteryAt = time.Now()
			}
			reply(w, 200, d.batteries)
		case "usage":
			d := &e.devices
			d.usageMu.Lock()
			defer d.usageMu.Unlock()
			open := codexOpen()
			if open && time.Since(d.quotaAt) > 2*time.Minute {
				ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
				limits := quota(ctx)
				if ctx.Err() == nil {
					d.limits = limits
					d.quotaAt = time.Now()
				}
				cancel()
			}
			if open && time.Since(d.tokenAt) > 2*time.Minute {
				d.tokens = latestTokens()
				d.tokenAt = time.Now()
			}
			reply(w, 200, usage{open, d.limits, d.tokens})
		default:
			http.NotFound(w, r)
		}
	})
	m.HandleFunc("GET /api/tasks/{list}", e.taskRoute(remote))
	m.HandleFunc("POST /api/tasks/{list}/{task}", e.taskRoute(remote))
	calendar := func(w http.ResponseWriter, r *http.Request) {
		if remote && !e.enabled("calendar") {
			http.NotFound(w, r)
			return
		}
		if e.google.calendarEnabled() {
			now := time.Now()
			from, to, err := calendarWindow(r, now)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			ctx, cancel := googleContext(w, r)
			defer cancel()
			entries, err := e.google.agenda(ctx, now, from, to, r.Method == http.MethodPost)
			if err != nil {
				http.Error(w, err.Error(), 502)
				return
			}
			reply(w, 200, entries)
			return
		}
		e.calendar.read(w, r)
	}
	m.HandleFunc("GET /api/device/calendar", calendar)
	m.HandleFunc("POST /api/device/calendar", calendar)
	if !remote {
		m.HandleFunc("GET /api/clockr/projects", clockrProjects)
	}
	m.HandleFunc("POST /api/clockr/{tab}/{id}/{action}/{confirm}", e.clockrAction)
	m.HandleFunc("POST /api/audio/{kind}/{value}", e.setAudio)
}
func (e *Editor) setAudio(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	n, err := strconv.Atoi(r.PathValue("value"))
	if err != nil || n < 0 || n > 100 || kind == "mic" && n > 1 || kind != "mic" && kind != "volume" {
		http.Error(w, "Invalid audio action", 400)
		return
	}
	if !e.enabled(kind) {
		http.NotFound(w, r)
		return
	}
	e.devices.audioMu.Lock()
	defer e.devices.audioMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.deck.Live || e.dev {
		http.Error(w, "Dry run", 403)
		return
	}
	state, err := native.Audio(kind, n)
	if err != nil {
		http.Error(w, "Audio device unavailable", 503)
		return
	}
	e.devices.audio, e.devices.audioAt = state, time.Now()
	reply(w, 200, state)
}
func iconPack(w http.ResponseWriter, r *http.Request) {
	exe, err := os.Executable()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(filepath.Dir(exe), "icons", "mdi.json")
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 24<<20 {
		http.Error(w, "Choose an icon pack to start.", 404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	http.ServeFile(w, r, path)
}
