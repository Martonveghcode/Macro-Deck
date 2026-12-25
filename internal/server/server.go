// Package server exposes one authenticated loopback origin. The command
// endpoint accepts registered IDs only. Editing uses dedicated routes.
package server

import (
	"context"
	"crypto/rand"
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
	http             *http.Server
	listener         net.Listener
	store            *state.Store
	engine           Engine
	key              string
	host             string
	rx, tx, requests atomic.Uint64
	stop             context.CancelFunc
}

func Listen(port int, web fs.FS, store *state.Store, engine Engine, editors ...*Editor) (*Server, error) {
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.Background())
	s := &Server{store: store, engine: engine, key: rand.Text(), host: ln.Addr().String(), stop: stop}
	s.listener = counterListener{ln, s}
	mux := http.NewServeMux()
	for _, ed := range editors {
		ed.routes(mux)
	}
	mux.HandleFunc("GET /api/events", s.stream)
	mux.HandleFunc("POST /api/run/{id}", s.start)
	mux.HandleFunc("DELETE /api/run/{id}/{run}", s.cancel)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]bool{"ok": true}) })
	static := http.FileServerFS(web)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/settings" {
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
	s.http = &http.Server{Handler: s.guard(mux), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 8192, BaseContext: func(net.Listener) context.Context { return ctx }}
	return s, nil
}
func (s *Server) URL() string                        { return "http://" + s.host + "/#" + s.key }
func (s *Server) Serve() error                       { return s.http.Serve(s.listener) }
func (s *Server) Shutdown(ctx context.Context) error { s.stop(); return s.http.Shutdown(ctx) }
func (s *Server) Stats() (uint64, uint64, uint64)    { return s.rx.Load(), s.tx.Load(), s.requests.Load() }

func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'none'")
		origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
		if r.Host != s.host || (origin != "" && origin != "http://"+s.host) || (site != "" && site != "same-origin" && site != "none") {
			http.Error(w, "forbidden", 403)
			return
		}
		edit := r.Method == "PUT" && (r.URL.Path == "/api/settings" || r.URL.Path == "/api/home/token" || r.URL.Path == "/api/home/action")
		if !edit && (r.ContentLength != 0 || len(r.TransferEncoding) > 0) {
			http.Error(w, "no body allowed", 413)
			return
		}
		if r.URL.RawQuery != "" || r.URL.RawPath != "" || r.URL.ForceQuery {
			http.Error(w, "bad request", 400)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.key)) != 1 {
			http.Error(w, "authentication required", 401)
			return
		}
		if edit || strings.HasPrefix(r.URL.Path, "/api/pick/") || (r.Method == "DELETE" && r.URL.Path == "/api/home/token") {
			if origin != "http://"+s.host {
				http.Error(w, "local editor only", 403)
				return
			}
			if edit && r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "JSON required", 415)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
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
	events, unsubscribe := s.store.Subscribe()
	if events == nil {
		http.Error(w, "too many streams", 503)
		return
	}
	defer unsubscribe()
	w.Header().Set("Content-Type", "text/event-stream")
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

// Count HTTP bytes at the TCP boundary, including headers and chunk framing.
type counterListener struct {
	net.Listener
	s *Server
}

func (l counterListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return counterConn{c, l.s}, nil
}

type counterConn struct {
	net.Conn
	s *Server
}

func (c counterConn) Read(b []byte) (int, error) {
	n, e := c.Conn.Read(b)
	c.s.rx.Add(uint64(n))
	return n, e
}
func (c counterConn) Write(b []byte) (int, error) {
	n, e := c.Conn.Write(b)
	c.s.tx.Add(uint64(n))
	return n, e
}
