package home

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"macrodeck/internal/secret"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"macrodeck/internal/config"
)

func TestReadOnlyHome(t *testing.T) {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	if os.Getenv("MACRODECK_VERIFY_HOME") != "1" {
		t.Skip("opt in to read-only checks against the paired PC")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	updates := make(chan View, 8)
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "MacroDeck")
	opt, err := LoadOptions(filepath.Join(root, "home.local.json"))
	if err != nil {
		t.Fatal(err)
	}
	c := New(ctx, opt.Server, filepath.Join(root, "home.dpapi"), func(v View) {
		select {
		case updates <- v:
		default:
		}
	})
	defer c.Close()
	c.Configure(opt)
	c.Enable(true)
	for {
		select {
		case v := <-updates:
			if v.Status == "connecting" {
				continue
			}
			if v.Status != "connected" {
				t.Fatalf("Home status %s", v.Status)
			}
			data, err := os.ReadFile(filepath.Join(root, "deck.local.json"))
			if err != nil {
				t.Fatal(err)
			}
			deck, err := config.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			deck.Defaults()
			for _, p := range deck.Home.Presets {
				for _, step := range p.Steps {
					_, _, err := service(step, v.Devices)
					if err != nil {
						t.Fatal(p.Name, err)
					}
				}
			}
			for _, d := range v.Devices {
				if d.Fallback != nil {
					for op := range d.Fallback {
						path, _, err := service(d.ID+"/"+op, v.Devices)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("%s route: %s", op, path)
					}
				}
			}
			t.Logf("Received %d relevant entities. No services executed.", len(v.Devices))
			return
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
func TestWindowsCredential(t *testing.T) {
	raw := []byte("this-is-not-a-token")
	out, err := secret.Protect(raw, "test", true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), string(raw)) {
		t.Fatal("unprotected credential")
	}
	if _, err = secret.Protect(out, "other", false); err == nil {
		t.Fatal("origin was not bound")
	}
	back, err := secret.Protect(out, "test", false)
	if err != nil || string(back) != string(raw) {
		t.Fatal(err)
	}
}
func TestRoutes(t *testing.T) {
	devices := []Device{{ID: "automation.demo"}, {ID: "cover.test", Features: 15}, {ID: "light.test", Dimmable: true, Color: true}, {ID: "scene.demo"}, {ID: "switch.demo"}, {ID: "light.missing", State: "unavailable"}}
	for cmd, want := range map[string]string{
		"light.test/color/ff0022": "light/turn_on", "light.test/brightness/43": "light/turn_on", "light.test/off": "light/turn_off",
		"cover.test/position/50": "cover/set_cover_position", "cover.test/stop": "cover/stop_cover", "cover.test/close": "cover/close_cover", "cover.test/open": "cover/open_cover",
		"automation.demo" + "/activate": "automation/trigger", "scene.demo/activate": "scene/turn_on", "switch.demo/toggle": "switch/toggle",
	} {
		got, body, err := service(cmd, devices)
		if err != nil || got != "services/"+want {
			t.Fatal(cmd, got, err)
		}
		if want == "automation/trigger" && body["skip_condition"] != false {
			t.Fatal("conditions bypassed")
		}
		if strings.Contains(cmd, "color") && fmt.Sprint(body["rgb_color"]) != "[255 0 34]" {
			t.Fatal(body)
		}
	}
	for _, cmd := range []string{"light.test/on/100", "light.missing/toggle", "light.bad/toggle", "switch.demo_auto_update_enabled/off", "automation.unrelated/activate", "cover.test/position/101", "light.test/../../anything", "homeassistant/restart", "cover.test/on", "preset/2"} {
		if _, _, err := service(cmd, devices); err == nil {
			t.Fatal("unexpected permission", cmd)
		}
	}
}
func TestOnlyLocalMockReceivesCommand(t *testing.T) {
	calls := 0
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/services/cover/set_cover_position" || r.Header.Get("Authorization") != "Bearer mock" {
			t.Error("wrong service or credential")
		}
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil || body["position"] != float64(32) || body["entity_id"] != "cover.demo" {
			t.Error("invalid service data")
		}
		calls++
		fmt.Fprint(w, "[]")
	}))
	defer mock.Close()
	ctx := context.Background()
	c := New(ctx, mock.URL, filepath.Join(t.TempDir(), "fake"), func(View) {})
	c.token = "mock"
	c.set(View{"connected", []Device{{ID: "cover.demo", Features: 15}}})
	defer c.Close()
	if err := c.Run(ctx, []string{"cover.demo/position/32", "light.invented/on"}); err == nil || calls != 0 {
		t.Fatal("partial execution")
	}
	if err := c.Run(ctx, []string{"cover.demo/position/32"}); err != nil || calls != 1 {
		t.Fatal(err)
	}
}
