package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestPromptInbox(t *testing.T) {
	f := setup(t, nil)
	request := func(method, path, data string, status int) *http.Response {
		r := f.request(method, path, data)
		r.Header.Del("Authorization")
		if method == "POST" {
			r.Header.Set("Content-Type", "text/plain; charset=utf-8")
		}
		if method == "PATCH" {
			r.Header.Set("Content-Type", "application/json")
		}
		return f.send(t, r, status)
	}
	request("GET", "/prompt", "", 204).Body.Close()
	request("POST", "/prompt", "  ", 400).Body.Close()
	request("POST", "/prompt", strings.Repeat("x", 8193), 413).Body.Close()
	bad := f.request("POST", "/prompt", "danger")
	bad.Header.Set("Content-Type", "text/plain")
	bad.Header.Set("Origin", "https://example.org")
	f.send(t, bad, 403).Body.Close()
	for i := 1; i <= 12; i++ {
		request("POST", "/prompt", fmt.Sprintf("test %d", i), 201).Body.Close()
	}
	res := request("GET", "/prompt", "", 200)
	data, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if string(data) != "test 12" || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/plain") {
		t.Fatal(string(data))
	}
	stream := request("GET", "/prompt/events", "", 200)
	defer stream.Body.Close()
	reader := bufio.NewReader(stream.Body)
	next := func() promptSnapshot {
		t.Helper()
		line, err := reader.ReadString('\n')
		var snap promptSnapshot
		if err != nil || json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &snap) != nil {
			t.Fatalf("bad event %s %v", line, err)
		}
		reader.ReadString('\n')
		return snap
	}
	h := next().History
	if len(h) != 10 || h[0].Text != "test 12" || h[9].Text != "test 3" || h[0].ID != res.Header.Get("X-Prompt-ID") {
		t.Fatal(h)
	}
	path := "/prompt/" + h[0].ID
	for _, status := range []string{"working", "finished", "failed"} {
		request("PATCH", path, `{"status":"`+status+`"}`, 200).Body.Close()
		if got := next().History[0].Status; got != status {
			t.Fatal(got)
		}
	}
	request("PATCH", path, `{"status":"run"}`, 400).Body.Close()
	request("PATCH", "/prompt/missing", `{"status":"working"}`, 404).Body.Close()
	request("GET", "/prompt/inbox", "", 200).Body.Close()
	f.server.prompts.receive("a new prompt", "alexa")
	if p := next().History[0]; p.Source != "alexa" || p.Status != "received" {
		t.Fatal(p)
	}
	res = request("GET", "/prompt/history", "", 200)
	defer res.Body.Close()
	if json.NewDecoder(res.Body).Decode(&h) != nil || len(h) != 10 || h[1].Status != "failed" {
		t.Fatal(h)
	}
}

func TestPromptNetworkReadOnly(t *testing.T) {
	f := setup(t, nil)
	ed := &Editor{path: filepath.Join(t.TempDir(), "deck.json")}
	d := newRemoteDeck(f.server, ed, fstest.MapFS{}, 0)
	defer d.close()
	handler := originGuard("192.168.1.2:8768", d.guard(netip.MustParsePrefix("192.168.1.2/24")))
	check := func(method, path, peer string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, "http://192.168.1.2:8768"+path, nil)
		r.RemoteAddr = peer + ":43210"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d", method, path, w.Code)
		}
	}
	check(http.MethodGet, "/prompt/history", "192.168.1.5", 401)
	f.server.sharePrompts.Store(true)
	check("GET", "/prompt/history", "192.168.1.5", 200)
	check("GET", "/prompt/history", "192.168.2.5", 403)
	check("GET", "/api/events", "192.168.1.5", 401)
	check("POST", "/prompt", "192.168.1.5", 403)
}
