package home

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"macrodeck/internal/config"
)

// This server is the sole destination of every request in the live routing
// test, including the credential exchange. No real device is addressable.
func TestLocalRefreshStreamAndServices(t *testing.T) {
	const clientID = "http://localhost/"
	ids := []string{"automation.first", "automation.second", "automation.third"}
	t.Setenv("MACRODECK_HA_TOKEN", "")
	var exchanges atomic.Int32
	type record struct {
		Path, Entity string
		Skip         *bool
	}
	calls := make(chan record, 10)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != "refresh_token" || r.FormValue("refresh_token") != "fixture" || r.FormValue("client_id") != clientID {
			t.Error("wrong refresh request")
		}
		exchanges.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "access", "expires_in": 1800})
	})
	mux.HandleFunc("GET /api/websocket", func(w http.ResponseWriter, r *http.Request) {
		u := websocket.Upgrader{}
		ws, err := u.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		_ = ws.SetReadDeadline(time.Now().Add(8 * time.Second))
		send := func(payload any) {
			if err := ws.WriteJSON(payload); err != nil {
				t.Error(err)
			}
		}
		send(map[string]string{"type": "auth_required"})
		var req struct {
			Type  string
			Token string `json:"access_token"`
			ID    int
			Event string `json:"event_type"`
		}
		if ws.ReadJSON(&req) != nil || req.Type != "auth" || req.Token != "access" {
			t.Error("wrong WebSocket credential")
			return
		}
		send(map[string]string{"type": "auth_ok"})
		if ws.ReadJSON(&req) != nil || req.Type != "subscribe_events" || req.Event != "state_changed" {
			t.Error("missing subscription")
			return
		}
		send(map[string]any{"type": "result", "id": req.ID, "success": true})
		if ws.ReadJSON(&req) != nil || req.Type != "get_states" {
			t.Error("missing snapshot")
			return
		}
		snapshot := []map[string]any{}
		for _, id := range []string{ids[0], ids[1], ids[2], "light.demo", "switch.unrelated", "sensor.other"} {
			snapshot = append(snapshot, map[string]any{"entity_id": id, "state": "on"})
		}
		send(map[string]any{"type": "result", "id": req.ID, "success": true, "result": snapshot})
		send(map[string]any{"type": "event", "event": map[string]any{"data": map[string]any{"entity_id": "light.demo", "new_state": map[string]any{"entity_id": "light.demo", "state": "off"}}}})
		_, _, _ = ws.ReadMessage()
	})
	mux.HandleFunc("POST /api/services/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access" {
			t.Error("incorrect service credential")
		}
		var body struct {
			ID   string `json:"entity_id"`
			Skip *bool  `json:"skip_condition"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid JSON")
		}
		calls <- record{r.URL.Path, body.ID, body.Skip}
		_, _ = w.Write([]byte("[]"))
	})
	mock := httptest.NewServer(mux)
	defer mock.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	updates := make(chan View, 8)
	c := New(ctx, mock.URL, filepath.Join(t.TempDir(), "fake"), func(v View) {
		select {
		case updates <- v:
		case <-ctx.Done():
		}
	})
	defer c.Close()
	c.Configure(Options{Extra: ids, ClientID: clientID})
	c.token = "refresh:fixture"
	c.Enable(true)
	for _, want := range []string{"on", "off"} {
		for {
			select {
			case v := <-updates:
				if v.Status == "connecting" {
					continue
				}
				if v.Status != "connected" || len(v.Devices) != 4 || v.Devices[3].ID != "light.demo" || v.Devices[3].State != want {
					t.Fatalf("invalid projection: %+v", v)
				}
			case <-ctx.Done():
				t.Fatal("missing state change")
			}
			break
		}
	}
	var d config.Deck
	d.Defaults()
	for i := range d.Home.Presets {
		d.Home.Presets[i].Steps = []string{ids[i] + "/activate"}
	}
	for i, shortcut := range d.Home.Presets {
		if err := c.Run(ctx, shortcut.Steps); err != nil {
			t.Fatal(err)
		}
		call := <-calls
		if call.Path != "/api/services/automation/trigger" || call.Entity != []string{ids[0], ids[1], ids[2]}[i] || call.Skip == nil || *call.Skip {
			t.Fatal("incorrect shortcut action", call)
		}
	}
	if err := c.Run(ctx, []string{"light.demo/on", "light.demo/off"}); err != nil {
		t.Fatal(err)
	}
	if (<-calls).Path != "/api/services/light/turn_on" || (<-calls).Path != "/api/services/light/turn_off" {
		t.Fatal("incorrect action order")
	}
	if exchanges.Load() != 1 {
		t.Fatal("expected to reuse the short-lived credential")
	}
	c.Enable(false)
	if err := c.Run(ctx, d.Home.Presets[0].Steps); err == nil || len(calls) != 0 {
		t.Fatal("disabled command escaped")
	}
}
