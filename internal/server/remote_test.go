package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"macrodeck/internal/config"
)

func TestPairedDisplay(t *testing.T) {
	f := setup(t, nil)
	ed := &Editor{path: filepath.Join(t.TempDir(), "deck.json"), deck: config.Deck{Slots: []string{"test0"}}}
	d := newRemoteDeck(f.server, ed, fstest.MapFS{}, 0)
	defer d.close()
	d.server = &http.Server{}
	d.setProfile(remoteProfile{IP: "192.168.1.2"})
	handler := originGuard("192.168.1.2:8768", d.guard(netip.MustParsePrefix("192.168.1.2/24")))
	const url = "http://192.168.1.2:8768"
	var cookie *http.Cookie
	req := func(method, path, body string) *http.Request {
		r := httptest.NewRequest(method, url+path, strings.NewReader(body))
		r.RemoteAddr = "192.168.1.3:51243"
		r.Header.Set("Origin", url)
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		return r
	}
	send := func(r *http.Request, status int) *http.Response {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s got %d want %d", r.URL.Path, w.Code, status)
		}
		return w.Result()
	}
	code := func() string {
		t.Helper()
		w := httptest.NewRecorder()
		d.manage(w, req("PUT", "/api/remote", `{"ip":"192.168.1.2"}`))
		var v struct{ Code string }
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v.Code) != 8 {
			t.Fatal("missing code")
		}
		return `{"code":"` + v.Code + `"}`
	}
	login := func(body string, status int) *http.Response { return send(req("POST", "/api/login", body), status) }
	r := req("GET", "/api/events", "")
	r.Header.Set("Authorization", "Bearer "+f.server.key)
	send(r, 401)
	send(req("POST", "/api/markets", `{"symbols":["MSFT"]}`), 401)
	send(req("POST", "/api/news/0/brief", ""), 401)
	first := code()
	r = req("POST", "/api/login", first)
	r.RemoteAddr = "192.168.2.3:51111"
	send(r, 403)
	r.RemoteAddr = "192.168.1.3:51111"
	r.Header.Set("Origin", "https://unrelated.example")
	send(r, 403)
	for range 4 {
		login(`{"code":"bad"}`, 401)
	}
	login(`{"code":"bad"}`, 429)
	login(first, 401)
	expired := code()
	d.until = time.Now().Add(-time.Second)
	login(expired, 401)
	active := code()
	cookie = login(active, 204).Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge <= 0 {
		t.Fatal("unsafe or transient cookie")
	}
	login(active, 401)
	data, err := os.ReadFile(d.file)
	if err != nil || strings.Contains(string(data), cookie.Value) {
		t.Fatal("session persistence")
	}
	for _, path := range []string{"/api/remote", "/api/settings", "/settings"} {
		send(req("GET", path, ""), 404)
	}
	send(req("POST", "/api/markets/search", `{"query":"MSFT"}`), 413)
	ed.deck.Display = &config.Display{Widgets: []config.Widget{{Kind: "stocks", Stocks: &config.StockOptions{Symbols: []string{"MSFT"}}}}}
	send(req("POST", "/api/markets", `{"symbols":["unknown"]}`), 200)
	ed.deck.Display.Widgets = append(ed.deck.Display.Widgets, config.Widget{Kind: "news", ID: "brief", Topic: "astronomy"})
	send(req("POST", "/api/news/0/brief", `{"topic":"override"}`), 413)
	send(req("POST", "/api/news/0/unknown", ""), 404)
	send(req("POST", "/api/news/0/brief", ""), 403)
	send(req("POST", "/api/pick/file", ""), 405)
	send(req("POST", "/api/run/test1", ""), 404)
	send(req("POST", "/api/run/test0", ""), 202)
	r = req("POST", "/api/run/test0", "")
	r.Header.Del("Origin")
	send(r, 403)
	old := d.session
	next := login(code(), 204).Cookies()[0]
	if old.Err() != context.Canceled {
		t.Fatal("old streams still valid")
	}
	send(req("GET", "/api/settings", ""), 401)
	cookie = next
	send(req("POST", "/api/logout", ""), 204)
	send(req("POST", "/api/run/test0", ""), 401)
}

func TestRemoteManagementNeedsPC(t *testing.T) {
	f := setup(t, nil)
	h := f.server.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		r := f.request(method, "/api/remote", "")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://"+f.server.host)
		test := func(want int) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != want {
				t.Fatalf("%s got %d want %d", method, w.Code, want)
			}
		}
		test(204)
		r.Header.Del("Origin")
		if method != "GET" {
			test(403)
		}
		r.Header.Del("Authorization")
		test(401)
	}
}
