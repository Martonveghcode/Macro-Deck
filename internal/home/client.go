// Package home talks only to the configured Home Assistant origin. Credentials
// never enter SSE frames, macro definitions, logs or browser storage.
package home

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"macrodeck/internal/config"
)

type Device struct {
	Fallback   map[string]string `json:"fallback,omitempty"`
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	State      string            `json:"state"`
	Features   int               `json:"features"`
	Brightness *float64          `json:"brightness,omitempty"`
	Position   *float64          `json:"position,omitempty"`
	Color      bool              `json:"color"`
	Dimmable   bool              `json:"dimmable"`
}
type View struct {
	Status  string   `json:"status"`
	Devices []Device `json:"devices"`
}
type entity struct {
	ID         string `json:"entity_id"`
	State      string `json:"state"`
	Attributes struct {
		Name       string   `json:"friendly_name"`
		Features   int      `json:"supported_features"`
		Modes      []string `json:"supported_color_modes"`
		Brightness *float64 `json:"brightness"`
		Position   *float64 `json:"current_position"`
	} `json:"attributes"`
}

func (e entity) device() Device {
	a := e.Attributes
	name := a.Name
	if name == "" {
		name = e.ID
	}
	d := Device{ID: e.ID, Name: name, State: e.State, Features: a.Features, Position: a.Position, Brightness: a.Brightness}
	for _, mode := range a.Modes {
		if mode != "onoff" && mode != "unknown" {
			d.Dimmable = true
		}
		if slices.Contains([]string{"hs", "xy", "rgb", "rgbw", "rgbww"}, mode) {
			d.Color = true
		}
	}
	return d
}
func (c *Client) project(items []entity) []Device {
	out := []Device{}
	for _, it := range items {
		if c.allowed(it.ID) {
			out = append(out, c.device(it))
		}
	}
	sortDevices(out)
	return out
}
func sortDevices(d []Device) {
	slices.SortFunc(d, func(a, b Device) int { return strings.Compare(a.ID, b.ID) })
}

type Client struct {
	base, file string
	clientID   string
	extra      map[string]bool
	fallback   map[string]map[string]string
	http       *http.Client
	mu         sync.RWMutex
	manage     sync.Mutex
	auth       sync.Mutex
	access     string
	expires    time.Time
	token      string
	view       View
	enabled    bool
	ctx        context.Context
	stop       context.CancelFunc
	wg         sync.WaitGroup
	publish    func(View)
}

func New(ctx context.Context, base, file string, publish func(View)) *Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	c := &Client{ctx: ctx, base: base, file: file, publish: publish, http: &http.Client{Transport: tr, Timeout: 28 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	c.token = c.loadToken()
	if v := os.Getenv("MACRODECK_HA_TOKEN"); v != "" {
		c.token = v
	}
	return c
}
func (c *Client) set(v View) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if reflect.DeepEqual(c.view, v) {
		return
	}
	c.view = v
	c.publish(v)
}
func (c *Client) View() View { c.mu.RLock(); defer c.mu.RUnlock(); return c.view }
func (c *Client) request(ctx context.Context, key, path string, data any) ([]Device, error) {
	var body io.Reader
	method := "GET"
	if data != nil {
		method = "POST"
		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+"/api/"+path, body)
	if err != nil {
		return nil, errors.New("invalid Home Assistant endpoint")
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("Home Assistant is unreachable")
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return nil, errors.New("Home Assistant rejected this token or permission")
	}
	if res.StatusCode != 200 {
		return nil, errors.New("Home Assistant refused the request")
	}
	if data != nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return nil, nil
	}
	var items []entity
	if err = json.NewDecoder(io.LimitReader(res.Body, 24<<20)).Decode(&items); err != nil {
		return nil, errors.New("invalid Home Assistant states")
	}
	return c.project(items), nil
}
func (c *Client) Connect(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if len(token) < 16 || len(token) > 8192 || strings.ContainsAny(token, " \r\n\t") {
		return errors.New("enter a valid access token")
	}
	c.manage.Lock()
	defer c.manage.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	devices, err := c.request(ctx, token, "states", nil)
	if err != nil {
		return err
	}
	if err = c.saveToken(token); err != nil {
		return errors.New("could not save the Windows credential")
	}
	c.halt()
	c.clearAccess()
	c.mu.Lock()
	c.token = token
	c.mu.Unlock()
	c.set(View{"connected", devices})
	c.start()
	return nil
}
func (c *Client) Forget() error {
	c.manage.Lock()
	defer c.manage.Unlock()
	if err := c.saveToken(""); err != nil {
		return errors.New("could not remove local credential")
	}
	c.halt()
	c.clearAccess()
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
	c.set(View{Status: "unpaired"})
	return nil
}
func (c *Client) Enable(on bool) {
	c.manage.Lock()
	defer c.manage.Unlock()
	if c.enabled == on && c.View().Status != "" {
		return
	}
	c.halt()
	c.enabled = on
	c.start()
}
func (c *Client) start() {
	if c.token == "" {
		c.set(View{Status: "unpaired"})
		return
	}
	if !c.enabled {
		c.set(View{Status: "disabled"})
		return
	}
	ctx, stop := context.WithCancel(c.ctx)
	c.stop = stop
	c.wg.Add(1)
	go func() { defer c.wg.Done(); c.watch(ctx, c.token) }()
}
func (c *Client) halt() {
	if c.stop != nil {
		c.stop()
		c.wg.Wait()
		c.stop = nil
	}
}
func (c *Client) Close() {
	c.manage.Lock()
	defer c.manage.Unlock()
	c.halt()
	c.http.CloseIdleConnections()
}

// Only enumerated entities and supported operations can produce service calls.
func service(command string, devices []Device) (string, map[string]any, error) {
	if err := config.ValidateCommand(command, false); err != nil {
		return "", nil, err
	}
	p := strings.Split(command, "/")
	i := slices.IndexFunc(devices, func(d Device) bool { return d.ID == p[0] })
	if i >= 0 && strings.HasPrefix(p[0], "cover.") && devices[i].State == "unavailable" {
		if scene := devices[i].Fallback[p[1]]; strings.HasPrefix(scene, "scene.") {
			return service(scene+"/activate", devices)
		}
	}
	if i < 0 || devices[i].State == "unavailable" {
		return "", nil, errors.New("device unavailable")
	}
	d := devices[i]
	domain, _, _ := strings.Cut(p[0], ".")
	params := map[string]any{"entity_id": p[0]}
	name := map[string]string{"on": "turn_on", "off": "turn_off", "toggle": "toggle", "activate": "turn_on", "open": "open_cover", "close": "close_cover", "stop": "stop_cover", "position": "set_cover_position", "color": "turn_on", "brightness": "turn_on"}[p[1]]
	if domain == "automation" {
		name = "trigger"
		params["skip_condition"] = false
	}
	if domain == "cover" {
		mask := map[string]int{"open": 1, "close": 2, "position": 4, "stop": 8}[p[1]]
		if mask&d.Features == 0 {
			return "", nil, errors.New("unsupported curtain operation")
		}
	}
	if len(p) == 3 {
		switch p[1] {
		case "color":
			if !d.Color {
				return "", nil, errors.New("light has no color control")
			}
			n, _ := strconv.ParseUint(p[2], 16, 24)
			params["rgb_color"] = []int{int(n >> 16), int(n >> 8 & 255), int(n & 255)}
		case "brightness":
			if !d.Dimmable {
				return "", nil, errors.New("light is not dimmable")
			}
			params["brightness_pct"], _ = strconv.Atoi(p[2])
		case "position":
			params["position"], _ = strconv.Atoi(p[2])
		}
	}
	return "services/" + domain + "/" + name, params, nil
}
func (c *Client) Run(ctx context.Context, steps []string) error {
	if len(steps) == 0 {
		return errors.New("shortcut not assigned")
	}
	c.mu.RLock()
	v, key := c.view, c.token
	c.mu.RUnlock()
	if key == "" || v.Status != "connected" {
		return errors.New("Home Assistant is offline")
	}
	key, err := c.accessToken(ctx, key)
	if err != nil {
		return err
	}
	type call struct {
		route string
		args  map[string]any
	}
	calls := make([]call, len(steps))
	for i, step := range steps {
		path, args, err := service(step, v.Devices)
		if err != nil {
			return err
		}
		calls[i] = call{path, args}
	}
	for _, call := range calls {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := c.request(ctx, key, call.route, call.args); err != nil {
			return err
		}
	}
	return nil
}
