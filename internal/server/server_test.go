package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"macrodeck/internal/config"
	"macrodeck/internal/macros"
	"macrodeck/internal/state"
)

type fixture struct {
	server *Server
	client *http.Client
	engine *macros.Engine
	done   chan error
}

func setup(t *testing.T, runner macros.Runner) *fixture {
	t.Helper()
	d := config.Deck{Profile: "Test", Workers: 2, Timeout: 5000, Live: runner != nil}
	for i := 0; i < 6; i++ {
		id := fmt.Sprintf("test%d", i)
		d.Slots = append(d.Slots, id)
		d.Macros = append(d.Macros, config.Macro{Button: config.Button{ID: id, Label: id}, Action: config.Action{Type: "text", Value: "PRIVATE TEST VALUE"}})
	}
	store := state.New(d)
	e := macros.New(d, runner, nil, store)
	web := fstest.MapFS{"index.html": {Data: []byte("ok")}, "assets/app.js": {Data: []byte("asset")}}
	s, err := Listen(0, web, store, e)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{s, &http.Client{Timeout: 4 * time.Second}, e, make(chan error, 1)}
	go func() { f.done <- s.Serve() }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		if err := s.Shutdown(ctx); err != nil {
			t.Error(err)
		}
		if err := e.Shutdown(ctx); err != nil {
			t.Error(err)
		}
		select {
		case err := <-f.done:
			if err != http.ErrServerClosed {
				t.Error(err)
			}
		case <-ctx.Done():
			t.Error("shutdown timeout")
		}
		f.client.CloseIdleConnections()
	})
	return f
}
func (f *fixture) request(method, path, body string) *http.Request {
	req, err := http.NewRequest(method, "http://"+f.server.host+path, strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Authorization", "Bearer "+f.server.key)
	return req
}
func (f *fixture) send(t *testing.T, req *http.Request, status int) *http.Response {
	t.Helper()
	res, err := f.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != status {
		res.Body.Close()
		t.Fatalf("%s %s got %d want %d", req.Method, req.URL.Path, res.StatusCode, status)
	}
	return res
}
func TestValidation(t *testing.T) {
	f := setup(t, nil)
	for _, c := range []struct {
		path, header, value, body string
		status                    int
	}{
		{"/api/run/test0", "Authorization", "", "", 401},
		{"/api/run/test0", "Origin", "https://unrelated.example", "", 403},
		{"/api/run/test0", "Host", "other.example", "", 403},
		{"/api/run/test0", "Sec-Fetch-Site", "cross-site", "", 403},
		{"/api/run/test0", "", "", "{\"value\":\"ignored\"}", 413},
		{"/api/run/test0?cmd=x", "", "", "", 400},
		{"/api/run/test0%2Fmore", "", "", "", 400},
		{"/api/run/missing", "", "", "", 404},
		{"/api/run/media:unknown", "", "", "", 404},
		{"/api/run/test0", "", "", "", 202},
	} {
		r := f.request("POST", c.path, c.body)
		if c.header == "Host" {
			r.Host = c.value
		} else if c.header != "" {
			r.Header.Set(c.header, c.value)
		}
		f.send(t, r, c.status).Body.Close()
	}
	res := f.send(t, f.request("GET", "/assets/app.js", ""), 200)
	defer res.Body.Close()
	if !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatal("missing cache headers")
	}
	r := f.request("GET", "/api/events", "")
	r.Header.Del("Authorization")
	f.send(t, r, 401).Body.Close()
	if got := f.server.store; got == nil {
		t.Fatal("missing state")
	}
}

type frame struct {
	Kind string
	Seq  uint64
	Data json.RawMessage
}

func readEvent(t *testing.T, r *bufio.Reader) frame {
	t.Helper()
	line, err := r.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "data: ") || strings.Contains(line, "PRIVATE TEST VALUE") {
		t.Fatalf("bad or unsafe event: %v", err)
	}
	var e frame
	if err = json.Unmarshal([]byte(line[6:]), &e); err != nil {
		t.Fatal(err)
	}
	if end, _ := r.ReadString('\n'); end != "\n" {
		t.Fatal("bad SSE terminator")
	}
	return e
}
func TestStreamReconnectAndShutdown(t *testing.T) {
	f := setup(t, nil)
	stream := f.send(t, f.request("GET", "/api/events", ""), 200)
	r := bufio.NewReader(stream.Body)
	if readEvent(t, r).Kind != "snapshot" {
		t.Fatal("expected snapshot")
	}
	f.send(t, f.request("POST", "/api/run/test1", ""), 202).Body.Close()
	for i, status := range []string{"running", "simulated"} {
		msg := readEvent(t, r)
		if msg.Seq != uint64(i+1) || msg.Kind != "result" || !strings.Contains(string(msg.Data), status) {
			t.Fatal("bad delta")
		}
	}
	stream.Body.Close()
	second := f.send(t, f.request("GET", "/api/events", ""), 200)
	defer second.Body.Close()
	snapshot := readEvent(t, bufio.NewReader(second.Body))
	if snapshot.Seq != 2 || snapshot.Kind != "snapshot" || !strings.Contains(string(snapshot.Data), "simulated") {
		t.Fatal("bad resync")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := f.server.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(second.Body); err != nil {
		t.Fatal(err)
	}
}

type blocker struct{}

func (blocker) Run(ctx context.Context, _ config.Action) error { <-ctx.Done(); return ctx.Err() }
func TestConcurrentRequests(t *testing.T) {
	f := setup(t, blocker{})
	var wg sync.WaitGroup
	type ack struct {
		run uint64
		id  string
	}
	accepted := make(chan ack, 32)
	for i := range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("test%d", i%6)
			resp, err := f.client.Do(f.request("POST", "/api/run/"+id, ""))
			if err != nil {
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			switch resp.StatusCode {
			case 202:
				var j struct{ Run uint64 }
				if err := json.NewDecoder(resp.Body).Decode(&j); err != nil {
					t.Error(err)
					return
				}
				accepted <- ack{j.Run, id}
			case 429:
			default:
				t.Errorf("unexpected response %d", resp.StatusCode)
			}
		}()
	}
	wg.Wait()
	close(accepted)
	if len(accepted) != 2 {
		t.Fatalf("accepted %d jobs, expected 2", len(accepted))
	}
	for job := range accepted {
		path := fmt.Sprintf("/api/run/%s/%d", job.id, job.run)
		f.send(t, f.request("DELETE", path, ""), 204).Body.Close()
	}
}

