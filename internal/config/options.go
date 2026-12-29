package config

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Rect struct {
	PanelStyle
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Shape   string `json:"shape"`
	Surface string `json:"surface,omitempty"`
}
type Display struct {
	NoGrid        bool         `json:"noGrid,omitempty"`
	SwitchAt      []string     `json:"switchAt,omitempty"`
	HideTime      bool         `json:"hideTime,omitempty"`
	Chrome        PanelStyle   `json:"chrome,omitempty"`
	MediaFallback string       `json:"mediaFallback,omitempty"`
	Widgets       []Widget     `json:"widgets,omitempty"`
	MediaColors   *MediaColors `json:"mediaColors,omitempty"`
	Tiles         []Rect       `json:"tiles"`
	Columns       []int        `json:"columns"`
	Rows          []int        `json:"rows"`
	Free          bool         `json:"free"`
	Accent        string       `json:"accent"`
	Surface       string       `json:"surface"`
	Background    string       `json:"background"`
	Wallpaper     *Wallpaper   `json:"wallpaper,omitempty"`
	Radius        int          `json:"radius"`
	Gap           int          `json:"gap"`
	IconSize      int          `json:"iconSize"`
	FontSize      int          `json:"fontSize"`
	HideLabels    bool         `json:"hideLabels"`
	HideEmpty     bool         `json:"hideEmpty"`
	HideClock     bool         `json:"hideClock"`
	HideMedia     bool         `json:"hideMedia"`
	HideDial      bool         `json:"hideDial"`
	TwelveHour    bool         `json:"twelveHour"`
	HideDate      bool         `json:"hideDate,omitempty"`
	ClockStyle    string       `json:"clockStyle,omitempty"`
	ClockColor    string       `json:"clockColor,omitempty"`
	ClockAccent   string       `json:"clockAccent,omitempty"`
	ClockSize     int          `json:"clockSize,omitempty"`
}
type Preset struct {
	Original    string   `json:"original,omitempty"`
	Description string   `json:"description,omitempty"`
	Name        string   `json:"name"`
	Steps       []string `json:"steps"`
}
type Home struct {
	HideScenes      bool              `json:"hideScenes,omitempty"`
	HideUnavailable bool              `json:"hideUnavailable,omitempty"`
	Enabled         bool              `json:"enabled"`
	Presets         []Preset          `json:"presets"`
	Hidden          []string          `json:"hidden"`
	Order           []string          `json:"order"`
	Names           map[string]string `json:"names,omitempty"`
}

func init() {
	for _, icon := range []string{"lamp", "lightbulb", "blinds", "home", "moon", "sun", "power", "star", "music", "monitor", "sparkles", "mouse", "terminal", "coffee", "heart", "lock", "book", "camera", "headphones", "film", "palette", "gamepad", "rocket", "timer"} {
		icons[icon] = true
	}
}

// Coordinates use a fixed reference canvas. The browser scales all dimensions together.
func DefaultDisplay() *Display {
	d := &Display{Accent: "#58a6ff", Surface: "#161b22", Background: "#0d1117", Radius: 6, Gap: 14, IconSize: 48, FontSize: 21}
	d.Columns = []int{231, 231, 231, 231}
	d.Rows = []int{173, 173, 173, 173}
	for i := range 16 {
		d.Tiles = append(d.Tiles, Rect{X: (i % 4) * 231, Y: (i / 4) * 173, Width: 231, Height: 173, Shape: "default"})
	}
	d.Tiles = append(d.Tiles, Rect{X: 924, Width: 370, Height: 317, Shape: "default"}, Rect{X: 924, Y: 317, Width: 370, Height: 375, Shape: "default"})
	return d
}
func (d *Deck) Defaults() {
	if d.Macros == nil {
		d.Macros = []Macro{}
	}
	if d.Display == nil {
		d.Display = DefaultDisplay()
	} else if d.Display.Columns == nil && d.Display.Rows == nil {
		// Earlier profiles store only the individual rectangles.
		base := DefaultDisplay()
		d.Display.Columns, d.Display.Rows = base.Columns, base.Rows
	}
	if d.Home == nil {
		d.Home = &Home{Enabled: true, Presets: []Preset{{Name: "Shortcut 1"}, {Name: "Shortcut 2"}, {Name: "Shortcut 3"}}}
	}
	if d.Home.Hidden == nil {
		d.Home.Hidden = []string{}
	}
	if d.Home.Order == nil {
		d.Home.Order = []string{}
	}
	for i := range d.Home.Presets {
		if d.Home.Presets[i].Steps == nil {
			d.Home.Presets[i].Steps = []string{}
		}
	}
}
func tracksFit(tracks []int, minimum, remaining int) bool {
	for _, size := range tracks {
		if size < minimum || size > remaining {
			return false
		}
		remaining -= size
	}
	return remaining == 0
}

func (d Deck) validateOptions() error {
	count := 16
	if v := d.Display; v != nil && (v.Columns != nil || v.Rows != nil) {
		if !tracksFit(v.Columns, 100, 924) || !tracksFit(v.Rows, 84, 692) {
			return errors.New("invalid grid dimensions")
		}
		count = len(v.Columns) * len(v.Rows)
	}
	if len(d.Slots) != count {
		return errors.New("slot count does not match the grid")
	}
	if v := d.Display; v != nil {
		if !v.Chrome.valid() {
			return errors.New("invalid dashboard appearance")
		}
		if err := v.validateWidgets(); err != nil {
			return err
		}
		if err := v.Wallpaper.validate(); err != nil {
			return err
		}
		switch v.ClockStyle {
		case "", "classic", "minimal", "duotone", "stacked":
		default:
			return errors.New("invalid clock style")
		}
		if (v.ClockColor != "" && !color.MatchString(v.ClockColor)) ||
			(v.ClockAccent != "" && !color.MatchString(v.ClockAccent)) ||
			(v.ClockSize != 0 && (v.ClockSize < 50 || v.ClockSize > 120)) {
			return errors.New("invalid clock appearance")
		}
		if len(v.Tiles) != count+2 || !color.MatchString(v.Accent) || !color.MatchString(v.Surface) || !color.MatchString(v.Background) || v.Radius < 0 || v.Radius > 80 || v.Gap < 0 || v.Gap > 32 || v.IconSize < 22 || v.IconSize > 80 || v.FontSize < 12 || v.FontSize > 32 {
			return errors.New("invalid display settings")
		}
		for i, t := range v.Tiles {
			minHeight := 84
			if i >= count {
				minHeight = 40
			}
			if !t.PanelStyle.valid() || !validBounds(Frame{t.X, t.Y, t.Width, t.Height}, 100, minHeight, i >= count && t.Surface == "transparent") {
				return fmt.Errorf("widget %d is outside the dashboard", i+1)
			}
			if t.Surface != "" && t.Surface != "transparent" && !color.MatchString(t.Surface) {
				return errors.New("invalid tile background")
			}
			switch t.Shape {
			case "logo":
				if i >= count {
					return errors.New("fit to logo requires a button")
				}
			case "default", "pill", "square", "round", "circle":
			default:
				return errors.New("unrecognized widget shape")
			}
			// Only shortcuts participate in grid collisions. The final two
			// rectangles are the clock and Spotify's independent widget frames.
			if v.Free || i >= count {
				continue
			}
			for _, other := range v.Tiles[:i] {
				if t.X < other.X+other.Width && other.X < t.X+t.Width && t.Y < other.Y+other.Height && other.Y < t.Y+t.Height {
					return errors.New("widgets overlap")
				}
			}
		}
	}
	if h := d.Home; h != nil {
		for id, name := range h.Names {
			if !EntityID.MatchString(id) || !title(name) {
				return errors.New("invalid device name")
			}
		}
		if len(h.Presets) != 3 || len(h.Order) > 512 || len(h.Hidden) > 512 {
			return errors.New("invalid Home settings")
		}
		for _, list := range [][]string{h.Order, h.Hidden} {
			for _, id := range list {
				if !EntityID.MatchString(id) {
					return errors.New("invalid Home device")
				}
			}
		}
		for _, p := range h.Presets {
			if !title(p.Name) || len(p.Steps) > 64 || len(p.Description) > 160 || (p.Original != "" && ValidateCommand(p.Original, false) != nil) {
				return errors.New("each shortcut needs a name and at most 64 steps")
			}
			for _, s := range p.Steps {
				if err := ValidateCommand(s, false); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

var EntityID = regexp.MustCompile("^(light|cover|scene|script|automation|switch)[.][a-z0-9_]{1,240}$")
var rgb = regexp.MustCompile("^[0-9a-fA-F]{6}$")

func ValidateCommand(s string, allowPreset bool) error {
	bad := errors.New("invalid Home Assistant action")
	p := strings.Split(s, "/")
	if allowPreset && len(p) == 2 && p[0] == "preset" && (p[1] == "0" || p[1] == "1" || p[1] == "2") {
		return nil
	}
	if len(p) < 2 || !EntityID.MatchString(p[0]) {
		return bad
	}
	domain, _, _ := strings.Cut(p[0], ".")
	if len(p) == 2 {
		switch domain {
		case "scene", "script", "automation":
			if p[1] == "activate" {
				return nil
			}
		case "cover":
			if p[1] == "open" || p[1] == "stop" || p[1] == "close" {
				return nil
			}
		case "light", "switch":
			if p[1] == "on" || p[1] == "off" || p[1] == "toggle" {
				return nil
			}
		}
	}
	if len(p) == 3 {
		if domain == "light" && p[1] == "color" && rgb.MatchString(p[2]) {
			return nil
		}
		if domain == "light" && p[1] == "brightness" || domain == "cover" && p[1] == "position" {
			n, err := strconv.Atoi(p[2])
			if err == nil && n >= 0 && n <= 100 {
				return nil
			}
		}
	}
	return bad
}
