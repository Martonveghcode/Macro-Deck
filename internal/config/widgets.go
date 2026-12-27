package config

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type PanelStyle struct {
	Hidden  bool            `json:"hidden,omitempty"`
	Parts   map[string]Part `json:"parts,omitempty"`
	Gap     *int            `json:"gap,omitempty"`
	Padding *int            `json:"padding,omitempty"`
	Align   string          `json:"align,omitempty"`
	Opacity *int            `json:"opacity,omitempty"`
	Radius  *int            `json:"radius,omitempty"`
	Fill    string          `json:"fill,omitempty"`
}

func within(n *int, low, high int) bool { return n == nil || *n >= low && *n <= high }
func (s PanelStyle) valid() bool {
	if !within(s.Gap, 0, 100) || !within(s.Padding, 0, 100) || (s.Align != "" && s.Align != "start" && s.Align != "center" && s.Align != "end") {
		return false
	}
	for k, p := range s.Parts {
		if !validID.MatchString(k) || !p.valid() {
			return false
		}
	}
	return within(s.Opacity, 0, 100) && within(s.Radius, 0, 180) && (s.Fill == "" || color.MatchString(s.Fill))
}
func metric(m string) bool { return m == "price" || m == "change" || m == "both" }

type MediaColors struct {
	Previous string `json:"previous,omitempty"`
	Next     string `json:"next,omitempty"`
	Play     string `json:"play,omitempty"`
	Disc     string `json:"disc,omitempty"`
}

// Frames use board coordinates and are independent of shortcut grid tracks.
type Frame struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Widget struct {
	LastKnown bool     `json:"lastKnown,omitempty"`
	Agenda    *Agenda  `json:"agenda,omitempty"`
	Monitor   *Monitor `json:"monitor,omitempty"`
	Step      int      `json:"step,omitempty"`
	Filter    string   `json:"filter,omitempty"`
	OnlyOpen  bool     `json:"onlyOpen,omitempty"`
	Remaining bool     `json:"remaining,omitempty"`
	PanelStyle
	Topic       string        `json:"topic,omitempty"`
	ID          string        `json:"id"`
	Kind        string        `json:"kind"`
	Frame       Frame         `json:"frame"`
	Transparent bool          `json:"transparent,omitempty"`
	Stocks      *StockOptions `json:"stocks,omitempty"`
}

type StockOptions struct {
	Metrics  map[string]string `json:"metrics,omitempty"`
	Gap      *int              `json:"gap,omitempty"`
	ValueGap *int              `json:"valueGap,omitempty"`
	FontSize *int              `json:"fontSize,omitempty"`
	Symbols  []string          `json:"symbols"`
	Labels   map[string]string `json:"labels,omitempty"`
	View     string            `json:"view"`
	Metric   string            `json:"metric"`
	Columns  int               `json:"columns,omitempty"`
}

func validEffect(effect string) bool {
	switch effect {
	case "", "none", "press", "pop", "bounce", "tilt":
		return true
	}
	return false
}

func validSymbols(symbols []string) bool {
	seen := make(map[string]bool, len(symbols))
	for _, s := range symbols {
		if !ValidTicker(s) || seen[s] {
			return false
		}
		seen[s] = true
	}
	return len(symbols) > 0
}

func (v Display) validateWidgets() error {
	if c := v.MediaColors; c != nil {
		for _, s := range []string{c.Previous, c.Next, c.Play, c.Disc} {
			if s != "" && !color.MatchString(s) {
				return errors.New("invalid media control color")
			}
		}
	}
	ids := map[string]bool{}
	for _, w := range v.Widgets {
		f := w.Frame
		if !w.PanelStyle.valid() || !validID.MatchString(w.ID) || ids[w.ID] || f.X < 0 || f.Y < 0 || f.Width < 120 || f.Height < 40 || f.Width > 1294 || f.Height > 692 || f.X > 1294-f.Width || f.Y > 692-f.Height {
			return errors.New("invalid widget identifier or position")
		}
		ids[w.ID] = true
		if err := w.validateKind(); err != nil {
			return err
		}
		switch w.Kind {
		case "news":
			if w.Stocks != nil || strings.TrimSpace(w.Topic) == "" || utf8.RuneCountInString(w.Topic) > 180 || strings.IndexFunc(w.Topic, unicode.IsControl) >= 0 {
				return errors.New("enter a news topic of up to 180 characters")
			}
		case "stocks":
			if w.Topic != "" {
				return errors.New("unexpected stock topic")
			}
			s := w.Stocks
			if s == nil || !validSymbols(s.Symbols) {
				return errors.New("add at least one valid ticker and avoid duplicates within a widget")
			}
			if (s.View != "list" && s.View != "grid") || !metric(s.Metric) || !within(s.Gap, 0, 100) || !within(s.ValueGap, 0, 100) || !within(s.FontSize, 10, 64) || s.Columns < 0 || s.Columns > 10 {
				return errors.New("invalid stocks layout")
			}
			for k, m := range s.Metrics {
				if !ValidTicker(k) || !metric(m) {
					return errors.New("invalid ticker value")
				}
			}
			for k, l := range s.Labels {
				if !ValidTicker(k) || (l != "" && !title(l)) {
					return errors.New("invalid ticker label")
				}
			}
		}
	}
	if v.MediaFallback != "" && v.MediaFallback != "@clock" && !ids[v.MediaFallback] {
		return errors.New("unknown Spotify replacement")
	}
	return nil
}

// MarketFeed defines the allowed symbols. Browsers can request a subset of
// these for the visible tab, but cannot use the display as a quote proxy.
func (d Deck) MarketFeed() MarketSettings {
	m := MarketSettings{Minutes: 30}
	saved := map[string]bool{}
	add := func(symbols []string) {
		for _, s := range symbols {
			if !saved[s] {
				m.Symbols = append(m.Symbols, s)
				saved[s] = true
			}
		}
	}
	if d.Markets != nil {
		m.Minutes = d.Markets.Minutes
		if d.Assigned(StockSlot) {
			add(d.Markets.Symbols)
		}
	}
	collect := func(v *Display) {
		if v == nil {
			return
		}
		for _, w := range v.Widgets {
			if w.Stocks != nil {
				add(w.Stocks.Symbols)
			}
		}
	}
	collect(d.Display)
	for _, t := range d.Tabs {
		collect(t.Display)
	}
	return m
}
