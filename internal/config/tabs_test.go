package config

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExtraTabs(t *testing.T) {
	d := baseline(t)
	d.Defaults()
	d.Markets = &MarketSettings{Symbols: []string{"^GSPC", "BTC-USD"}, Minutes: 30}
	slots := make([]string, 16)
	slots[0], slots[1] = d.Slots[0], StockSlot
	d.Tabs = []Tab{{Profile: "Markets", Slots: slots, Display: DefaultDisplay()}}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	public, err := json.Marshal(d.PublicTabs())
	if err != nil || strings.Contains(string(public), "action") || !d.Assigned(StockSlot) {
		t.Fatal("bad projection", err)
	}
	for _, bad := range []func(*Deck){
		func(d *Deck) { d.Tabs[0].Profile = d.Profile },
		func(d *Deck) { d.Tabs[0].Display.Tiles[0].X = 100 },
		func(d *Deck) { d.Tabs[0].Slots[2] = "missing" },
		func(d *Deck) { d.Tabs[0].Slots[2] = StockSlot },
		func(d *Deck) { d.Markets.Minutes = 0 },
		func(d *Deck) { d.Markets.Symbols[0] = "../test" },
		func(d *Deck) { d.Tabs[0].Display.Wallpaper = &Wallpaper{} },
	} {
		b, _ := json.Marshal(d)
		test, err := Parse(b)
		if err != nil {
			t.Fatal(err)
		}
		bad(&test)
		if test.Validate() == nil {
			t.Fatal("invalid tab accepted")
		}
	}
}
