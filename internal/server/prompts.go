package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"macrodeck/internal/alexa"
)

func (s *Server) RunAlexa(ctx context.Context, cfg alexa.Settings) {
	s.sharePrompts.Store(cfg.ShareOnLAN)
	cfg.Run(ctx, func(text string) { s.prompts.receive(text, "alexa") }, s.prompts.connection)
}

func promptPath(path string) bool { return path == "/prompt" || strings.HasPrefix(path, "/prompt/") }

type prompt struct {
	ID       string    `json:"id"`
	Text     string    `json:"text"`
	Source   string    `json:"source"`
	Received time.Time `json:"receivedAt"`
	Status   string    `json:"status"`
}

type promptSnapshot struct {
	History []prompt `json:"history"`
	Alexa   string   `json:"alexa"`
}

// One bounded inbox per server. A slow reader never blocks another reader
// or Alexa. Each notification delivers the full current snapshot.
type inbox struct {
	mu      sync.Mutex
	state   promptSnapshot
	changed chan struct{}
	streams chan struct{}
}

func newInbox() *inbox {
	return &inbox{state: promptSnapshot{History: []prompt{}, Alexa: "disabled"}, changed: make(chan struct{}), streams: make(chan struct{}, 32)}
}
func (b *inbox) snapshot() (promptSnapshot, <-chan struct{}) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return promptSnapshot{History: slices.Clone(b.state.History), Alexa: b.state.Alexa}, b.changed
}
func (b *inbox) notifyLocked() {
	close(b.changed)
	b.changed = make(chan struct{})
}
func (b *inbox) connection(status string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state.Alexa != status {
		b.state.Alexa = status
		b.notifyLocked()
	}
}
func (b *inbox) receive(text, source string) prompt {
	p := prompt{ID: rand.Text(), Text: text, Source: source, Status: "received", Received: time.Now().UTC()}
	b.mu.Lock()
	defer b.mu.Unlock()
	h := b.state.History
	b.state.History = append([]prompt{p}, h[:min(len(h), 9)]...)
	b.notifyLocked()
	return p
}

func (b *inbox) routes(mux *http.ServeMux, local bool) {
	mux.HandleFunc("GET /prompt", func(w http.ResponseWriter, r *http.Request) {
		snap, _ := b.snapshot()
		if len(snap.History) == 0 {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Prompt-ID", snap.History[0].ID)
		io.WriteString(w, snap.History[0].Text)
	})
	mux.HandleFunc("GET /prompt/history", func(w http.ResponseWriter, r *http.Request) {
		snap, _ := b.snapshot()
		reply(w, 200, snap.History)
	})
	mux.HandleFunc("GET /prompt/events", b.events)
	if local {
		mux.HandleFunc("POST /prompt", b.submit)
		mux.HandleFunc("PATCH /prompt/{id}", b.update)
	}
}
func (b *inbox) submit(w http.ResponseWriter, r *http.Request) {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "text/plain" {
		http.Error(w, "Expected plain text", 415)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	if err != nil {
		http.Error(w, "Prompt too large", 413)
		return
	}
	text := strings.TrimSpace(string(data))
	if text == "" || !utf8.Valid(data) {
		http.Error(w, "Expected UTF-8 text", 400)
		return
	}
	reply(w, 201, b.receive(text, "local"))
}
func (b *inbox) update(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Expected JSON", 415)
		return
	}
	if !readJSON(w, r, 128, &body) {
		return
	}
	switch body.Status {
	case "working", "finished", "failed":
	default:
		http.Error(w, "Unknown status", 400)
		return
	}
	b.mu.Lock()
	for i, p := range b.state.History {
		if p.ID == r.PathValue("id") {
			p.Status = body.Status
			b.state.History[i] = p
			b.notifyLocked()
			b.mu.Unlock()
			reply(w, 200, p)
			return
		}
	}
	b.mu.Unlock()
	http.NotFound(w, r)
}
func (b *inbox) events(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	select {
	case b.streams <- struct{}{}:
		defer func() { <-b.streams }()
	default:
		http.Error(w, "Too many readers", 503)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	rc := http.NewResponseController(w)
	keep := time.NewTicker(20 * time.Second)
	defer keep.Stop()
	var changed <-chan struct{}
	for {
		// Comments keep idle SSE connections alive without serializing and
		// transmitting all ten entries or rerendering the inbox on every tick.
		frame := ": keepalive\n\n"
		if changed == nil {
			snapshot, next := b.snapshot()
			changed = next
			data, _ := json.Marshal(snapshot)
			frame = fmt.Sprintf("data: %s\n\n", data)
		}
		if rc.SetWriteDeadline(time.Now().Add(4*time.Second)) != nil {
			return
		}
		if _, err := io.WriteString(w, frame); err != nil || rc.Flush() != nil {
			return
		}
		if rc.SetWriteDeadline(time.Time{}) != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-changed:
			changed = nil
		case <-keep.C:
		}
	}
}
