package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"macrodeck/internal/config"
	"macrodeck/internal/home"
	"macrodeck/internal/macros"
	"macrodeck/internal/state"
)

func TestEditorSettings(t *testing.T) {
	t.Setenv("MACRODECK_HA_TOKEN", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "check.local.json")
	d := config.Deck{Port: config.DefaultPort, Version: 1, Workers: 2, Profile: "Original", Slots: make([]string, 16), Timeout: 1000}
	d.Defaults()
	d.Macros = []config.Macro{{Button: config.Button{ID: "first", Label: "First", Icon: "folder", Color: "#aaff00"}, Action: config.Action{Type: config.Website, Value: "https://example.com"}}}
	d.Slots[0] = "first"
	if err := config.Save(path, d); err != nil {
		t.Fatal(err)
	}
	store := state.New(d)
	engine := macros.New(d, nil, nil, store)
	h := home.New(context.Background(), "http://127.0.0.1:1", filepath.Join(dir, "no.dpapi"), store.Home)
	defer h.Close()
	h.Enable(true)
	engine.UseHome(h)
	ed := NewEditor(d, path, false, engine, store, h)
	d.Macros = append([]config.Macro{}, d.Macros...)
	d.Display = config.DefaultDisplay()
	srv, err := Listen(0, fstest.MapFS{"index.html": {Data: []byte("OK")}}, store, engine, ed)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{server: srv, client: &http.Client{Timeout: time.Second * 5}, engine: engine}
	go srv.Serve()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		f.client.CloseIdleConnections()
		if err := srv.Shutdown(ctx); err != nil {
			t.Error(err)
		}
		if err := engine.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	send := func(route, rev string, body any, status int) {
		t.Helper()
		data, _ := json.Marshal(body)
		req := f.request("PUT", route, string(data))
		req.Header.Set("If-Match", rev)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://"+srv.host)
		f.send(t, req, status).Body.Close()
	}
	f.send(t, f.request("GET", "/settings", ""), 200).Body.Close()
	get := f.request("GET", "/api/settings", "")
	get.Header.Del("Authorization")
	f.send(t, get, 401).Body.Close()
	f.send(t, f.request("PUT", "/api/settings", "{}"), 403).Body.Close()
	send("/api/settings", "1", map[string]string{"extra": "no"}, 400)
	d.Live = true
	send("/api/settings", "1", d, 403)
	d.Live = false
	old := d.Macros[0].Action
	d.Macros[0].Action = config.Action{Type: config.Executable, Value: "C:\\test\\not-chosen.exe"}
	send("/api/settings", "1", d, 403)
	d.Macros[0].Action = old
	d.Display.Tiles[0].Width++
	send("/api/settings", "1", d, 400)
	d.Display.Tiles[0].Width--
	d.Profile = "Changed"
	events, cancel := store.Subscribe()
	defer cancel()
	<-events
	send("/api/settings", "1", d, 200)
	select {
	case event := <-events:
		var msg struct {
			Kind string
			Data state.Snapshot
		}
		if json.Unmarshal(event, &msg) != nil || msg.Kind != "snapshot" || msg.Data.Profile != "Changed" || msg.Data.Revision != 2 {
			t.Fatal("missing updated snapshot")
		}
	case <-time.After(time.Second):
		t.Fatal("no settings update")
	}
	send("/api/settings", "1", d, 409)
	for filename, profile := range map[string]string{path: "Changed", path + ".bak": "Original"} {
		b, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		got, err := config.Parse(b)
		if err != nil || got.Profile != profile {
			t.Fatalf("bad persisted profile %q, err %v", got.Profile, err)
		}
	}
	send("/api/home/action", "", map[string]string{"command": "sensor.unrelated/toggle"}, 400)
	send("/api/home/action", "", map[string]string{"command": "preset/2"}, 202)
	for _, want := range []string{"running", "simulated"} {
		select {
		case event := <-events:
			var msg struct {
				Kind string
				Data state.Result
			}
			if json.Unmarshal(event, &msg) != nil || msg.Kind != "result" || msg.Data.Status != want {
				t.Fatalf("expected %s", want)
			}
		case <-time.After(time.Second):
			t.Fatal("no action result")
		}
	}
}
