package config

import (
	"fmt"
	"testing"
)

func TestWidgets(t *testing.T) {
	d := baseline(t)
	d.Defaults()
	d.PressEffect = "pop"
	d.Macros[0].PressEffect = "none"
	d.Display.MediaColors = &MediaColors{Previous: "#014538", Play: "#eeeeee"}
	list := &StockOptions{View: "list", Metric: "change", Symbols: []string{"^GSPC", "BRK-B", "0700.HK", "M&M.NS", "BTC-USD", "JPY=X", "GC=F"}}
	grid := &StockOptions{View: "grid", Metric: "both", Columns: 4, Symbols: []string{"BRK-B"}}
	for i := range 18 {
		grid.Symbols = append(grid.Symbols, fmt.Sprintf("TEST%d", i))
	}
	d.Display.Widgets = []Widget{
		{ID: "small", Frame: Frame{0, 0, 120, 40}, Kind: "stocks", Stocks: list},
		{ID: "big", Frame: Frame{0, 50, 900, 520}, Kind: "stocks", Stocks: grid},
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := d.MarketFeed(); len(got.Symbols) != 25 || got.Minutes != 30 {
		t.Fatal(got)
	}
	if len(d.Display.Public().Widgets) != 2 || d.Layout()[0].PressEffect != "none" {
		t.Fatal("missing public settings")
	}
	for _, bad := range []func(*Display){
		func(v *Display) { v.Widgets[1].ID = "small" },
		func(v *Display) { v.Widgets[0].Frame.X = 1200 },
		func(v *Display) { v.Widgets[0].Frame.Height = 39 },
		func(v *Display) { v.Widgets[1].Kind = "unknown" },
		func(v *Display) { v.MediaColors = &MediaColors{Disc: "wrong"} },
		func(v *Display) {
			v.Widgets[1].Stocks = &StockOptions{View: "grid", Metric: "price", Symbols: []string{"A", "A"}}
		},
	} {
		v := *d.Display
		v.Widgets = append([]Widget{}, v.Widgets...)
		bad(&v)
		if v.validateWidgets() == nil {
			t.Fatal("accepted invalid widget settings")
		}
	}
	d.Macros[0].PressEffect = "invalid"
	if d.Validate() == nil {
		t.Fatal("invalid shortcut animation")
	}
}

func TestNewsAndPanelOptions(t *testing.T) {
	zero, bad := 0, 101
	d := baseline(t)
	d.Defaults()
	d.Display.MediaFallback = "brief"
	w := Widget{ID: "brief", Kind: "news", Topic: "Space", Frame: Frame{80, 70, 200, 190}, PanelStyle: PanelStyle{Radius: &zero, Opacity: &zero}}
	d.Display.Widgets = []Widget{w}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Widget){
		func(w *Widget) { w.Topic = "   " },
		func(w *Widget) { w.Opacity = &bad },
		func(w *Widget) { w.Fill = "red" },
		func(w *Widget) { w.ID = "missing" },
		func(w *Widget) {
			w.Kind = "stocks"
			w.Topic = ""
			w.Stocks = &StockOptions{View: "list", Metric: "price", Symbols: []string{"MSFT"}, Metrics: map[string]string{"MSFT": "foo"}}
		},
	} {
		d.Display.Widgets[0] = w
		change(&d.Display.Widgets[0])
		if d.Validate() == nil {
			t.Fatal("invalid widget accepted")
		}
	}
	if (Action{Type: StoreApp, Value: "other!App"}).Validate() == nil {
		t.Fatal("unknown Store app")
	}
}

func TestDesignAndScheduleLimits(t *testing.T) {
	d := baseline(t)
	d.Defaults()
	d.Display.SwitchAt = []string{"18:00"}
	d.Display.Chrome.Parts = map[string]Part{"home": {Glyph: "M0 0 L12 12 L0 24 Z", OffsetX: -30, Scale: 175}}
	d.Display.Widgets = []Widget{
		{Kind: "calendar", ID: "agenda", Frame: Frame{Width: 300, Height: 320}, Agenda: &Agenda{Range: "seven", Layout: "columns", Max: 42}},
		{Kind: "system", ID: "stats", Frame: Frame{Width: 300, Height: 320}, Monitor: &Monitor{Metrics: []string{"gpu", "vram"}, Mode: "chart", Seconds: 2, History: 15, Columns: 2}},
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, part := range []Part{{Glyph: "M0 0 <script>"}, {Scale: 401}, {OffsetX: 501}, {Background: "url(bad)"}} {
		if part.valid() {
			t.Fatal("invalid element override accepted")
		}
	}
	for _, w := range []Widget{
		{Kind: "calendar", Agenda: &Agenda{Range: "month", Layout: "strip", Max: 1}},
		{Kind: "volume", Step: 0}, {Kind: "volume", Step: 51},
		{Kind: "system", Monitor: &Monitor{Metrics: []string{"cpu", "cpu"}, Mode: "both", History: 20, Seconds: 2, Columns: 1}},
		{Kind: "battery", Monitor: d.Display.Widgets[1].Monitor},
	} {
		if w.validateKind() == nil {
			t.Fatal("invalid options accepted for", w.Kind)
		}
	}
	for _, at := range []string{"18:00", "24:00", "9:00", "18:60"} {
		d.Tabs = []Tab{{Display: &Display{SwitchAt: []string{at}}}}
		if d.switches() == nil {
			t.Fatal("invalid or duplicate switch time", at)
		}
	}
}

func TestScenePathsStayLocal(t *testing.T) {
	src := &PhotoSource{ID: "test-source-id-1", Path: "private-folder"}
	d := Display{Wallpaper: &Wallpaper{Scenes: []Scene{{Options: &Wallpaper{Folder: src}}}}}
	public := d.Public().Wallpaper.Scenes[0].Options.Folder
	if public.ID != src.ID || public.Path != "" || d.Wallpaper.Scenes[0].Options.Folder.Path == "" {
		t.Fatal("scene redaction changed local source or exposed path")
	}
}

func TestFloatingAndTaskOptions(t *testing.T) {
	d := baseline(t)
	d.Defaults()
	clock := &d.Display.Tiles[len(d.Display.Tiles)-2]
	clock.Surface = "transparent"
	clock.X, clock.Y = 1100, -50
	d.Display.Widgets = []Widget{
		{ID: "task", Kind: "tasks", Frame: Frame{0, 0, 180, 240}, TaskLists: []string{"demo-1", "demo-2"}},
		{ID: "news", Kind: "news", Topic: "Test", Frame: Frame{0, 0, 180, 240}, HideSources: true, SiteCount: 3},
		{ID: "volume", Kind: "volume", Step: 5, Frame: Frame{0, 0, 180, 240}, PanelStyle: PanelStyle{ControlStyle: "glass"}},
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	for i, invalid := range []func(){
		func() { d.Display.Widgets[0].TaskLists[0] = "../test" },
		func() { d.Display.Widgets[1].SiteCount = 11 },
		func() { d.Display.Widgets[2].ControlStyle = "unknown" },
		func() { clock.Surface = "" },
	} {
		invalid()
		if d.Validate() == nil {
			t.Fatalf("invalid option %d accepted", i)
		}
		d.Display.Widgets[0].TaskLists[0] = "demo-1"
		d.Display.Widgets[1].SiteCount = 3
		d.Display.Widgets[2].ControlStyle = "glass"
	}
}
