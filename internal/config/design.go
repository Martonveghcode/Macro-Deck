package config

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Parts are visual overrides. Their names are resolved by the renderer,
// never interpreted as selectors or executable SVG.
type Part struct {
	OffsetX    int    `json:"offsetX,omitempty"`
	OffsetY    int    `json:"offsetY,omitempty"`
	Hidden     bool   `json:"hidden,omitempty"`
	Scale      int    `json:"scale,omitempty"`
	Color      string `json:"color,omitempty"`
	Background string `json:"background,omitempty"`
	Opacity    *int   `json:"opacity,omitempty"`
	Radius     int    `json:"radius,omitempty"`
	Padding    int    `json:"padding,omitempty"`
	Weight     int    `json:"weight,omitempty"`
	Glyph      string `json:"glyph,omitempty"`
}

var pathData = regexp.MustCompile(`^[Mm][MmLlHhVvCcSsQqTtAaZz0-9eE+., -]+$`)

func (p Part) valid() bool {
	return p.OffsetX >= -500 && p.OffsetX <= 500 && p.OffsetY >= -500 && p.OffsetY <= 500 && (p.Scale == 0 || p.Scale >= 10 && p.Scale <= 400) && p.Radius >= 0 && p.Radius <= 180 && p.Padding >= 0 && p.Padding <= 80 && within(p.Opacity, 0, 100) &&
		(p.Color == "" || color.MatchString(p.Color)) && (p.Background == "" || color.MatchString(p.Background)) && p.Weight >= 0 && p.Weight <= 900 &&
		(p.Glyph == "" || len(p.Glyph) <= 20000 && pathData.MatchString(p.Glyph))
}

type Monitor struct {
	Metrics  []string `json:"metrics"`
	Mode     string   `json:"mode"`
	Seconds  int      `json:"seconds"`
	History  int      `json:"history"`
	Columns  int      `json:"columns"`
	Absolute bool     `json:"absolute,omitempty"`
}
type Agenda struct {
	Range          string `json:"range"`
	Layout         string `json:"layout"`
	Max            int    `json:"max"`
	WeekNavigation bool   `json:"weekNavigation,omitempty"`
	HideRefresh    bool   `json:"hideRefresh,omitempty"`
}

var taskID = regexp.MustCompile("^[a-zA-Z0-9_=-]{1,512}$")

func ValidTaskID(id string) bool { return taskID.MatchString(id) }

func (w Widget) validateKind() error {
	if w.Kind != "tasks" && len(w.TaskLists) > 0 || w.Kind != "stocks" && w.Stocks != nil || w.Kind != "news" && w.Topic != "" || w.Kind != "calendar" && w.Agenda != nil || w.Kind != "system" && w.Monitor != nil {
		return errors.New("incompatible widget options")
	}
	switch w.Kind {
	case "clockr":
		if !slices.Contains([]string{"start", "pause", "stop", "delete"}, w.TimerAction) || w.ProjectID < 0 {
			return errors.New("invalid ClockR action or project")
		}
	case "system":
		m := w.Monitor
		if m == nil || len(m.Metrics) == 0 || !slices.Contains([]string{"numbers", "chart", "both"}, m.Mode) || m.Seconds < 1 || m.Seconds > 60 || m.History < 5 || m.History > 300 || m.Columns < 1 || m.Columns > 6 {
			return errors.New("invalid system monitor options")
		}
		for i, key := range m.Metrics {
			if !slices.Contains([]string{"cpu", "memory", "gpu", "vram", "down", "up"}, key) || slices.Contains(m.Metrics[:i], key) {
				return errors.New("invalid system metric")
			}
		}
	case "tasks":
		for i, id := range w.TaskLists {
			if !ValidTaskID(id) || slices.Contains(w.TaskLists[:i], id) {
				return errors.New("invalid task list")
			}
		}
	case "calendar":
		a := w.Agenda
		if a == nil || !slices.Contains([]string{"hour", "two", "today", "week", "seven"}, a.Range) || !slices.Contains([]string{"list", "columns", "strip"}, a.Layout) || a.Max < 1 || a.Max > 100 {
			return errors.New("invalid calendar options")
		}
	case "volume":
		if w.Step < 1 || w.Step > 50 {
			return errors.New("volume step must be 1–50")
		}
	case "battery":
		if len(w.Filter) > 100 || strings.ContainsAny(w.Filter, "\r\n") {
			return errors.New("invalid battery filter")
		}
	case "mic", "usage", "news", "output", "stocks", "prompt":
	default:
		return errors.New("unknown widget kind")
	}
	return nil
}
func validTime(v string) bool { _, err := time.Parse("15:04", v); return err == nil && len(v) == 5 }
func (d Deck) switches() error {
	seen := map[string]bool{}
	check := func(v *Display) bool {
		if v == nil {
			return true
		}
		for _, at := range v.SwitchAt {
			if !validTime(at) || seen[at] {
				return false
			}
			seen[at] = true
		}
		return true
	}
	if !check(d.Display) {
		return errors.New("use distinct tab switch times")
	}
	for _, t := range d.Tabs {
		if !check(t.Display) {
			return errors.New("use distinct tab switch times")
		}
	}
	return nil
}
