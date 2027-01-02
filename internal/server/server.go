// Package server exposes a private loopback editor and an optional paired dashboard.
package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"macrodeck/internal/macros"
	"macrodeck/internal/state"
)

type Engine interface {
	Start(string) (uint64, error)
	Cancel(string, uint64) bool
}
type Server struct {
	http      *http.Server
	listener  net.Listener
	store     *state.Store
	engine    Engine
	key       string
	host      string
	uiVersion string
	serverMetrics
	stop         context.CancelFunc
	remote       *remoteDeck
	prompts      *inbox
	sharePrompts atomic.Bool
}

func Listen(port int, web fs.FS, store *state.Store, engine Engine, editors ...*Editor) (*Server, error) {
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.Background())
	s := &Server{store: store, engine: engine, key: rand.Text(), host: ln.Addr().String(), stop: stop}
	s.listener = s.instrument(ln)
	// The entry page references the content-hashed dashboard assets.
	if web != nil {
		if index, err := fs.ReadFile(web, "index.html"); err == nil {
			s.uiVersion = fmt.Sprintf("%x", sha256.Sum256(index))
		}
	}
	s.prompts = newInbox()
	mux := http.NewServeMux()
	for _, ed := range editors {
		ed.routes(mux)
		if !ed.dev {
			s.remote = newRemoteDeck(s, ed, web, ln.Addr().(*net.TCPAddr).Port)
			mux.HandleFunc("GET /api/remote", s.remote.manage)
			mux.HandleFunc("PUT /api/remote", s.remote.manage)
			mux.HandleFunc("DELETE /api/remote", s.remote.manage)
		}
	}
	mux.HandleFunc("GET /api/events", s.stream)
	mux.HandleFunc("GET /api/media", s.stream)
	mux.HandleFunc("POST /api/run/{id}", s.start)
	mux.HandleFunc("DELETE /api/run/{id}/{run}", s.cancel)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]bool{"ok": true}) })
	mux.Handle("GET /", dashboard(web, true))
	local := http.NewServeMux()
	s.prompts.routes(local, true)
	local.Handle("GET /", dashboard(web, true))
	localhost := "localhost:" + strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	byName, byIP, deck := originGuard(localhost, local), originGuard(s.host, local), s.guard(mux)
	s.http = httpServer(ctx, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == localhost && (promptPath(r.URL.Path) || strings.HasPrefix(r.URL.Path, "/assets/")) {
			byName.ServeHTTP(w, r)
		} else if promptPath(r.URL.Path) {
			byIP.ServeHTTP(w, r)
		} else {
			deck.ServeHTTP(w, r)
		}
	}))
	return s, nil
}

const contentSecurityPolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'none'"

func dashboard(web fs.FS, editor bool) http.Handler {
	static := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/prompt/demo" {
			http.Redirect(w, r, "/prompt/inbox", http.StatusTemporaryRedirect)
			return
		}
		if r.URL.Path == "/" {
			w.Header().Set("Content-Security-Policy", contentSecurityPolicy+"; media-src 'self' https://dagammla.gitlab.io/keep-silk-open/media.mp3")
		}
		if editor && r.URL.Path == "/settings" || r.URL.Path == "/prompt/inbox" {
			r.URL.Path = "/"
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") && !strings.HasSuffix(r.URL.Path, "/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		static.ServeHTTP(w, r)
	})
}
func httpServer(ctx context.Context, h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 8192, BaseContext: func(net.Listener) context.Context { return ctx }}
}
func (s *Server) URL() string  { return "http://" + s.host + "/#" + s.key }
func (s *Server) Serve() error { return s.http.Serve(s.listener) }
func (s *Server) Shutdown(ctx context.Context) error {
	s.stop()
	err := s.http.Shutdown(ctx)
	if s.remote != nil {
		s.remote.close()
	}
	return err
}

func originGuard(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
		if r.Host != host || (origin != "" && origin != "http://"+host) || (site != "" && site != "same-origin" && site != "none") {
			http.Error(w, "forbidden", 403)
			return
		}
		calendarRequest := r.URL.Path == "/api/device/calendar" && (r.Method == http.MethodGet || r.Method == http.MethodPost)
		if r.URL.RawPath != "" || r.URL.ForceQuery || (r.URL.RawQuery != "" && !calendarRequest) {
			http.Error(w, "bad request", 400)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (s *Server) guard(next http.Handler) http.Handler {
	return originGuard(s.host, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.countRequest()
		edit := r.Method == "PUT" && (r.URL.Path == "/api/google" || r.URL.Path == "/api/calendar" || r.URL.Path == "/api/settings" || r.URL.Path == "/api/home/token" || r.URL.Path == "/api/home/action" || r.URL.Path == "/api/remote")
		edit = edit || (r.Method == "POST" && (r.URL.Path == "/api/markets" || r.URL.Path == "/api/markets/search"))
		if !edit && (r.ContentLength != 0 || len(r.TransferEncoding) > 0) {
			http.Error(w, "no body allowed", 413)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.key)) != 1 {
			http.Error(w, "authentication required", 401)
			return
		}
		if edit || (r.Method == http.MethodPost && r.URL.Path == "/api/device/calendar") || strings.HasPrefix(r.URL.Path, "/api/pick/") || (r.Method == "DELETE" && (r.URL.Path == "/api/home/token" || r.URL.Path == "/api/remote")) {
			if r.Header.Get("Origin") != "http://"+s.host {
				http.Error(w, "local editor only", 403)
				return
			}
			if edit && r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "JSON required", 415)
				return
			}
		}
		next.ServeHTTP(w, r)
	}))
}
func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	run, err := s.engine.Start(id)
	switch {
	case err == nil:
		reply(w, 202, map[string]uint64{"run": run})
	case errors.Is(err, macros.ErrBusy):
		http.Error(w, "busy", 429)
	case errors.Is(err, macros.ErrUnknown):
		http.Error(w, "unknown ID", 404)
	default:
		http.Error(w, "unavailable", 503)
	}
}
func (s *Server) cancel(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.ParseUint(r.PathValue("run"), 10, 64)
	if err != nil || n == 0 {
		http.Error(w, "bad run", 400)
		return
	}
	if !s.engine.Cancel(r.PathValue("id"), n) {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	subscribe := s.store.Subscribe
	if r.URL.Path == "/api/media" {
		subscribe = s.store.SubscribeMedia
	}
	events, unsubscribe := subscribe()
	if events == nil {
		http.Error(w, "too many streams", 503)
		return
	}
	defer unsubscribe()
	w.Header().Set("Content-Type", "text/event-stream")
	if s.uiVersion != "" {
		w.Header().Set("X-Deck-UI", s.uiVersion)
	}
	rc := http.NewResponseController(w)
	for {
		select {
		case <-r.Context().Done():
			return
		case data, ok := <-events:
			if !ok {
				return
			}
			if rc.SetWriteDeadline(time.Now().Add(4*time.Second)) != nil {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return
			}
			if rc.Flush() != nil {
				return
			}
			if rc.SetWriteDeadline(time.Time{}) != nil {
				return
			}
		}
	}
}
