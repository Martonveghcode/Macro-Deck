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
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"macrodeck/internal/config"
)

const sessionLife = 90 * 24 * time.Hour
const cookieName = "macrodeck_device"

// Only the hash of the single remembered browser's secret survives restart.
type remoteProfile struct {
	IP      string
	Digest  [32]byte
	Expires time.Time
}

type remoteDeck struct {
	mu           sync.Mutex
	file         string
	port         int
	networks     func() []netip.Prefix
	handler      http.Handler
	sharePrompts func() bool
	server       *http.Server
	profile      remoteProfile
	session      context.Context
	revoke       context.CancelFunc
	code         string
	until        time.Time
	attempts     int
}

func privateNetworks() []netip.Prefix {
	var out []netip.Prefix
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		p, err := netip.ParsePrefix(a.String())
		if err == nil && p.Addr().Is4() && p.Addr().IsPrivate() {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b netip.Prefix) int { return b.Addr().Compare(a.Addr()) })
	return out
}

func newRemoteDeck(s *Server, ed *Editor, web fs.FS, port int) *remoteDeck {
	d := &remoteDeck{file: ed.path + ".remote.local.json", port: port, networks: privateNetworks}
	// This listener has its own allowlist. It never mounts the editor mux.
	mux := http.NewServeMux()
	d.sharePrompts = s.sharePrompts.Load
	s.prompts.routes(mux, false)
	// Browsers only attach the pairing cookie under /api/. Keep these
	// read-only routes separate from the optional shared LAN inbox.
	mux.Handle("GET /api/prompt/inbox", http.StripPrefix("/api", dashboard(web, false)))
	mux.HandleFunc("GET /api/prompt/events", s.prompts.events)
	mux.Handle("GET /", dashboard(web, false))
	mux.HandleFunc("POST /api/login", d.login)
	mux.HandleFunc("POST /api/logout", d.logout)
	mux.HandleFunc("GET /api/events", s.stream)
	mux.HandleFunc("GET /api/media", s.stream)
	ed.deviceRoutes(mux, true)
	mux.HandleFunc("GET /api/markets", ed.marketData)
	mux.HandleFunc("POST /api/news/{tab}/{id}", ed.brief)
	mux.HandleFunc("POST /api/markets", ed.marketData)
	mux.HandleFunc("POST /api/run/{id}", ed.assigned(s.start))
	mux.HandleFunc("DELETE /api/run/{id}/{run}", ed.assigned(s.cancel))
	mux.HandleFunc("GET /api/background/{id}/{index}", ed.background)
	mux.HandleFunc("PUT /api/home/action", ed.command)
	d.handler = mux
	data, err := os.ReadFile(d.file)
	if err == nil {
		var saved remoteProfile
		if json.Unmarshal(data, &saved) == nil && saved.IP != "" {
			d.mu.Lock()
			err = d.listen(saved)
			d.mu.Unlock()
			if err != nil {
				slog.Warn("Pair the display again in Settings", "error", err)
			}
		}
	}
	return d
}

func (e *Editor) assigned(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		e.mu.Lock()
		defer e.mu.Unlock()
		if !e.deck.Assigned(id) && id != "media:previous" && id != "media:next" && id != "media:toggle" {
			http.NotFound(w, r)
			return
		}
		next(w, r)
	}
}

func (d *remoteDeck) setProfile(p remoteProfile) {
	if d.revoke != nil {
		d.revoke()
	}
	d.profile = p
	d.session, d.revoke = context.WithDeadline(context.Background(), p.Expires)
}

func (d *remoteDeck) save(p remoteProfile) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err = config.Replace(d.file, data); err != nil {
		return err
	}
	d.setProfile(p)
	return nil
}

// All listener and pairing changes are serialized by mu, including disk writes.
func (d *remoteDeck) listen(p remoteProfile) error {
	for _, network := range d.networks() {
		if network.Addr().String() != p.IP {
			continue
		}
		host := fmt.Sprintf("%s:%d", p.IP, d.port)
		ln, err := net.Listen("tcp4", host)
		if err != nil {
			return errors.New("Cannot listen on " + host + ". Check the port and try again.")
		}
		srv := httpServer(context.Background(), originGuard(host, d.guard(network)))
		d.server = srv
		d.setProfile(p)
		go func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				slog.Warn("Display listener stopped", "error", err)
			}
		}()
		return nil
	}
	return errors.New("Choose a private IPv4 address on this PC.")
}

func (d *remoteDeck) stop() {
	if d.server != nil {
		d.revoke()
		_ = d.server.Close()
		d.server = nil
	}
	d.profile = remoteProfile{}
	d.code = ""
}

func (d *remoteDeck) close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.stop()
}

// manage is reachable only from the bearer-authenticated PC editor.
func (d *remoteDeck) manage(w http.ResponseWriter, r *http.Request) {
	var input struct{ IP string }
	if r.Method == "PUT" && !readJSON(w, r, 128, &input) {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	switch r.Method {
	case "PUT":
		if d.server == nil {
			p := remoteProfile{IP: input.IP}
			if err := d.listen(p); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if d.save(p) != nil {
				d.stop()
				http.Error(w, "Cannot save display settings", 500)
				return
			}
		} else if input.IP != d.profile.IP {
			http.Error(w, "Turn off display access before changing networks.", 409)
			return
		}
		n, err := rand.Int(rand.Reader, big.NewInt(100000000))
		if err != nil {
			http.Error(w, "Cannot create a code", 500)
			return
		}
		d.code = fmt.Sprintf("%08d", n)
		d.until = time.Now().Add(10 * time.Minute)
		d.attempts = 5
	case "DELETE":
		if err := os.Remove(d.file); err != nil && !os.IsNotExist(err) {
			http.Error(w, "Cannot remove display settings", 500)
			return
		}
		d.stop()
	}
	if time.Now().After(d.until) {
		d.code = ""
	}
	ips := []string{}
	for _, network := range d.networks() {
		ips = append(ips, network.Addr().String())
	}
	reply(w, 200, map[string]any{"ips": ips, "ip": d.profile.IP, "port": d.port, "code": d.code,
		"until": d.until.UnixMilli(), "paired": time.Now().Before(d.profile.Expires)})
}

func (d *remoteDeck) guard(network netip.Prefix) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil || !network.Contains(peer.Addr()) || (!peer.Addr().IsPrivate() && !peer.Addr().IsLoopback()) {
			http.Error(w, "Local network only", 403)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "Same origin required", 403)
			return
		}
		login := r.URL.Path == "/api/login" && r.Method == "POST"
		if login || (r.Method == "POST" && r.URL.Path == "/api/markets") || (r.Method == "PUT" && r.URL.Path == "/api/home/action") {
			if r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "JSON required", 415)
				return
			}
		} else if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
			http.Error(w, "No body allowed", 413)
			return
		}
		public := (r.Method == "GET" || r.Method == "HEAD") && (r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/assets/") ||
			(promptPath(r.URL.Path) && d.sharePrompts != nil && d.sharePrompts()))
		if !public && !login {
			d.mu.Lock()
			session := d.auth(r)
			d.mu.Unlock()
			if session == nil {
				http.Error(w, "Sign in on this display", 401)
				return
			}
			if r.URL.Path == "/api/events" || r.URL.Path == "/api/media" || r.URL.Path == "/prompt/events" || r.URL.Path == "/api/prompt/events" {
				ctx, cancel := context.WithCancel(r.Context())
				defer cancel()
				defer context.AfterFunc(session, cancel)()
				r = r.WithContext(ctx)
			}
		}
		d.handler.ServeHTTP(w, r)
	})
}

func (d *remoteDeck) auth(r *http.Request) context.Context {
	c, err := r.Cookie(cookieName)
	if err != nil || d.server == nil || d.session.Err() != nil {
		return nil
	}
	hash := sha256.Sum256([]byte(c.Value))
	if subtle.ConstantTimeCompare(hash[:], d.profile.Digest[:]) != 1 {
		return nil
	}
	return d.session
}

func deviceCookie(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/api/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: age})
	w.WriteHeader(204)
}

func (d *remoteDeck) login(w http.ResponseWriter, r *http.Request) {
	var input struct{ Code string }
	if !readJSON(w, r, 128, &input) {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.code == "" || time.Now().After(d.until) {
		http.Error(w, "Get a new code in Settings on the PC.", 401)
		return
	}
	if subtle.ConstantTimeCompare([]byte(d.code), []byte(input.Code)) != 1 {
		d.attempts--
		if d.attempts == 0 {
			d.code = ""
			http.Error(w, "Too many tries. Get a new code on the PC.", 429)
			return
		}
		http.Error(w, "Incorrect code. Check the eight digits.", 401)
		return
	}
	token := rand.Text()
	if d.save(remoteProfile{IP: d.profile.IP, Digest: sha256.Sum256([]byte(token)), Expires: time.Now().Add(sessionLife)}) != nil {
		http.Error(w, "Cannot remember this display", 500)
		return
	}
	d.code = ""
	deviceCookie(w, token, int(sessionLife.Seconds()))
}

func (d *remoteDeck) logout(w http.ResponseWriter, r *http.Request) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.auth(r) != nil && d.save(remoteProfile{IP: d.profile.IP}) != nil {
		http.Error(w, "Could not sign out", 500)
		return
	}
	deviceCookie(w, "", -1)
}
