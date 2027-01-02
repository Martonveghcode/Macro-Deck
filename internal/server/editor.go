package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"macrodeck/internal/config"
	"macrodeck/internal/home"
	"macrodeck/internal/macros"
	"macrodeck/internal/state"
	native "macrodeck/internal/windows"
)

type Editor struct {
	clockrMu   sync.Mutex
	devices    devices
	calendar   calendarFeed
	google     googleService
	markets    marketCache
	news       newsService
	mu         sync.Mutex
	deck       config.Deck
	rev        uint64
	path       string
	dev        bool
	engine     *macros.Engine
	state      *state.Store
	home       *home.Client
	picker     sync.Mutex
	selections map[config.Action]bool
	photos     map[string]config.Action
}

func NewEditor(d config.Deck, path string, dev bool, engine *macros.Engine, s *state.Store, h *home.Client) *Editor {
	e := &Editor{calendar: calendarFeed{file: path + ".calendar.dpapi"}, deck: d, path: path, dev: dev, engine: engine, state: s, home: h, rev: 1, selections: map[config.Action]bool{}}
	e.google.file = path + ".google.dpapi"
	e.google.load()
	return e
}
func (e *Editor) routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/settings", e.read)
	e.deviceRoutes(m, false)
	m.HandleFunc("GET /api/icons", iconPack)
	m.HandleFunc("GET /api/google", e.google.status)
	m.HandleFunc("PUT /api/google", e.google.configure)
	m.HandleFunc("GET /api/google/lists", e.taskLists)
	m.HandleFunc("PUT /api/calendar", e.calendar.configure)
	m.HandleFunc("GET /api/calendar", e.calendar.status)
	m.HandleFunc("POST /api/news/{tab}/{id}", e.brief)
	m.HandleFunc("GET /api/news/models", e.news.models)
	m.HandleFunc("GET /api/markets", e.marketData)
	m.HandleFunc("POST /api/markets", e.marketData)
	m.HandleFunc("POST /api/markets/search", e.searchMarkets)
	m.HandleFunc("PUT /api/settings", e.write)
	m.HandleFunc("POST /api/pick/{kind}", e.pick)
	m.HandleFunc("GET /api/background/{id}/{index}", e.background)
	m.HandleFunc("PUT /api/home/token", e.pair)
	m.HandleFunc("DELETE /api/home/token", e.forget)
	m.HandleFunc("PUT /api/home/action", e.command)
}
func (e *Editor) read(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	reply(w, 200, map[string]any{"deck": e.deck, "revision": e.rev, "server": e.home.Origin(), "dev": e.dev, "path": e.path})
}
func readJSON(w http.ResponseWriter, r *http.Request, limit int64, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "Invalid or oversized JSON", 400)
		return false
	}
	return true
}
func (e *Editor) write(w http.ResponseWriter, r *http.Request) {
	var d config.Deck
	if !readJSON(w, r, 2<<20, &d) {
		return
	}
	if err := d.Validate(); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if d.Display == nil || d.Home == nil {
		http.Error(w, "Missing display or Home settings", 400)
		return
	}
	d.Defaults()
	e.mu.Lock()
	defer e.mu.Unlock()
	if r.Header.Get("If-Match") != strconv.FormatUint(e.rev, 10) {
		http.Error(w, "This deck changed. Reload settings before saving.", 409)
		return
	}
	if e.dev && d.Live {
		http.Error(w, "Development mode is dry run only", 403)
		return
	}
	if d.Live && !e.deck.Live && r.Header.Get("X-Enable-Live") != "confirmed" {
		http.Error(w, "Confirm live execution first", 403)
		return
	}
	if !e.approvedPhotos(d.Display.Wallpaper) {
		http.Error(w, "Choose pictures using the Windows picker", 403)
		return
	}
	allowed := map[config.Action]bool{}
	for _, m := range e.deck.Macros {
		allowed[m.Action] = true
	}
	for _, m := range d.Macros {
		a := m.Action
		if (a.Type == config.File || a.Type == config.Executable) && !allowed[a] && !e.selections[a] {
			http.Error(w, "Select the target using the Windows picker", 403)
			return
		}
	}
	err := e.engine.Update(d, func() error {
		if current, err := os.ReadFile(e.path); err == nil {
			if err = config.Replace(e.path+".bak", current); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		return config.Save(e.path, d)
	}, func() {
		e.rev++
		e.deck = d
		clear(e.selections)
		clear(e.photos)
		e.state.Settings(d, e.rev)
	})
	if errors.Is(err, macros.ErrBusy) {
		http.Error(w, "Wait for running actions to finish", 409)
		return
	}
	if err != nil {
		http.Error(w, "Could not save this configuration", 500)
		return
	}
	e.home.Enable(d.Home.Enabled)
	reply(w, 200, map[string]uint64{"revision": e.rev})
}
func (e *Editor) pick(w http.ResponseWriter, r *http.Request) {
	kind := config.Kind(r.PathValue("kind"))
	photo := kind == native.BackgroundImage || kind == native.BackgroundFolder
	if !photo && kind != config.File && kind != config.Executable {
		http.NotFound(w, r)
		return
	}
	if !e.picker.TryLock() {
		http.Error(w, "A file chooser is already open", 409)
		return
	}
	defer e.picker.Unlock()
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
	path, err := native.Pick(kind)
	if err != nil {
		http.Error(w, "Select a local file or folder on this PC", 400)
		return
	}
	if photo {
		e.selectPhoto(w, kind, path)
		return
	}
	if path != "" {
		e.mu.Lock()
		if len(e.selections) >= 128 {
			clear(e.selections)
		}
		e.selections[config.Action{Type: kind, Value: path}] = true
		e.mu.Unlock()
	}
	reply(w, 200, map[string]string{"value": path})
}
func (e *Editor) pair(w http.ResponseWriter, r *http.Request) {
	var key struct {
		Token string `json:"token"`
	}
	if !readJSON(w, r, 10<<10, &key) {
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(12 * time.Second))
	if err := e.home.Connect(r.Context(), key.Token); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(204)
}
func (e *Editor) forget(w http.ResponseWriter, r *http.Request) {
	if err := e.home.Forget(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(204)
}
func (e *Editor) command(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Command string `json:"command"`
	}
	if !readJSON(w, r, 512, &payload) {
		return
	}
	n, err := e.engine.StartHome(payload.Command)
	if errors.Is(err, macros.ErrBusy) {
		http.Error(w, "Busy", 429)
		return
	}
	if err != nil {
		http.Error(w, "Invalid Home command", 400)
		return
	}
	reply(w, 202, map[string]uint64{"run": n})
}
