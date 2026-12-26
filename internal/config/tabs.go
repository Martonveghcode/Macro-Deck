package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The original grid stays at the top level, preserving existing profiles.
// Additional grids share the macro library, wallpaper and Home connection.
const StockSlot = "@stocks"

type Tab struct {
	Profile string   `json:"profile"`
	Slots   []string `json:"slots"`
	Display *Display `json:"display"`
}
type PublicTab struct {
	Profile string    `json:"profile"`
	Slots   []*Button `json:"slots"`
	Display *Display  `json:"display"`
}
type MarketSettings struct {
	Symbols []string `json:"symbols"`
	Minutes int      `json:"minutes"`
}

var ticker = regexp.MustCompile(`^\^?[A-Z0-9][A-Z0-9.=-]{0,15}$`)

func (d Deck) validateTabs(ids map[string]bool) error {
	if len(d.Tabs) > 11 {
		return errors.New("use up to 12 dashboard tabs")
	}
	if m := d.Markets; m != nil {
		if m.Minutes < 5 || m.Minutes > 1440 || len(m.Symbols) < 1 || len(m.Symbols) > 12 {
			return errors.New("use 1–12 symbols and an interval of 5–1440 minutes")
		}
		for i, s := range m.Symbols {
			if !ticker.MatchString(s) || slices.Contains(m.Symbols[:i], s) {
				return errors.New("use distinct ticker symbols, such as ^GSPC and BTC-USD")
			}
		}
	}
	check := func(slots []string) error {
		for i, id := range slots {
			if id == "" {
				continue
			}
			if (!ids[id] && id != StockSlot) || slices.Contains(slots[:i], id) {
				return fmt.Errorf("unknown or repeated ID in slot %d", i+1)
			}
			if id == StockSlot && d.Markets == nil {
				return errors.New("configure the stocks widget first")
			}
		}
		return nil
	}
	if err := check(d.Slots); err != nil {
		return err
	}
	names := map[string]bool{strings.ToLower(strings.TrimSpace(d.Profile)): true}
	for _, t := range d.Tabs {
		key := strings.ToLower(strings.TrimSpace(t.Profile))
		if !title(t.Profile) || names[key] || t.Display == nil || t.Display.Wallpaper != nil {
			return errors.New("give each tab a distinct name and layout")
		}
		names[key] = true
		if err := (Deck{Display: t.Display, Slots: t.Slots}).validateOptions(); err != nil {
			return fmt.Errorf("%s: %w", t.Profile, err)
		}
		if err := check(t.Slots); err != nil {
			return fmt.Errorf("%s: %w", t.Profile, err)
		}
	}
	return nil
}

func (d Deck) PublicTabs() []PublicTab {
	var tabs []PublicTab
	for _, t := range d.Tabs {
		tabs = append(tabs, PublicTab{t.Profile, d.layout(t.Slots), t.Display.Public()})
	}
	return tabs
}
func (d Deck) Assigned(id string) bool {
	if slices.Contains(d.Slots, id) {
		return true
	}
	for _, tab := range d.Tabs {
		if slices.Contains(tab.Slots, id) {
			return true
		}
	}
	return false
}
