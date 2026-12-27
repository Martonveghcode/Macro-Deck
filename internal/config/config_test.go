package config

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func baseline(t *testing.T) Deck {
	t.Helper()
	data, err := os.ReadFile("../../config/deck.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func TestRegistry(t *testing.T) {
	d := baseline(t)
	if !d.Live || len(d.Macros) != 12 || d.Slots[12] != "" {
		t.Fatal("wrong shipping defaults")
	}
	pub, _ := json.Marshal(d.Layout())
	for _, m := range d.Macros {
		if strings.Contains(string(pub), m.Action.Value) {
			t.Fatal("value disclosed")
		}
	}
}
func TestGridProfiles(t *testing.T) {
	d := baseline(t)
	d.Defaults()
	v := d.Display
	v.Columns, v.Rows = nil, nil
	v.Tiles[0].Width -= 7
	if err := d.Validate(); err != nil {
		t.Fatal("legacy profile rejected", err)
	}
	d.Defaults()
	if len(v.Columns) != 4 || len(v.Rows) != 4 || v.Tiles[0].Width != 224 {
		t.Fatal("migration changed existing layout")
	}
	d.Slots = d.Slots[:12]
	v.Rows = []int{200, 230, 262}
	v.Tiles = append(v.Tiles[:12], v.Tiles[16:]...)
	v.Tiles[0].Shape = "logo"
	v.Tiles[0].Surface = "#102030"
	v.Tiles[12].Surface = "transparent"
	v.Tiles[0].X = 17
	if d.Validate() == nil {
		t.Fatal("overlap accepted on grid")
	}
	v.Free = true
	if err := d.Validate(); err != nil {
		t.Fatal("valid free layout rejected", err)
	}
	for _, bad := range []func(*Display){
		func(v *Display) { v.Rows = []int{1, 1, 690} },
		func(v *Display) { v.Columns[0]++ },
		func(v *Display) { v.Rows = nil },
		func(v *Display) { v.Tiles = v.Tiles[:13] },
		func(v *Display) { v.Tiles[0].Surface = "url(example)" },
		func(v *Display) { v.Tiles[12].Shape = "logo" },
		func(v *Display) { v.Tiles[2].X = 1294 },
	} {
		data, _ := json.Marshal(d)
		copy, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		bad(copy.Display)
		if copy.Validate() == nil {
			t.Error("accepted invalid grid settings")
		}
	}
}

func TestFloatingClock(t *testing.T) {
	d := baseline(t)
	d.Defaults()
	v := d.Display
	clock := &v.Tiles[len(d.Slots)]
	clock.Surface, clock.X, clock.Y = "transparent", 750, 200
	v.ClockStyle, v.ClockColor, v.ClockAccent, v.ClockSize = "stacked", "#ffffff", "#ff8844", 120
	if err := d.Validate(); err != nil {
		t.Fatal("transparent clock should overlap both buttons and player", err)
	}
	clock.Surface = ""
	if err := d.Validate(); err != nil {
		t.Fatal("independent widget placement rejected", err)
	}
	clock.Surface = "transparent"
	for _, change := range []func(*Display){
		func(d *Display) { d.ClockSize = 121 },
		func(d *Display) { d.ClockSize = 49 },
		func(d *Display) { d.ClockAccent = "url(test)" },
		func(d *Display) { d.ClockColor = "red" },
		func(d *Display) { d.ClockStyle = "bad" },
	} {
		bad := *v
		change(&bad)
		d.Display = &bad
		if d.Validate() == nil {
			t.Error("accepted invalid clock settings")
		}
	}
}

func TestRejectInvalid(t *testing.T) {
	for _, mutate := range []func(*Deck){
		func(d *Deck) { d.Version++ }, func(d *Deck) { d.Port = 0 }, func(d *Deck) { d.Workers = 0 },
		func(d *Deck) { d.Timeout = 99999 }, func(d *Deck) { d.Slots = d.Slots[:15] },
		func(d *Deck) { d.Slots[12] = "absent" }, func(d *Deck) { d.Slots[0] = d.Slots[1] },
		func(d *Deck) { d.Macros[0].ID = "media:next" }, func(d *Deck) { d.Macros[0].Label = "" },
		func(d *Deck) { d.Macros[0].ID = d.Macros[1].ID },
		func(d *Deck) { d.Macros[0].Color = "url(x)" }, func(d *Deck) { d.Macros[0].Icon = "absent" },
	} {
		d := baseline(t)
		mutate(&d)
		if d.Validate() == nil {
			t.Error("accepted invalid deck")
		}
	}
	for _, raw := range []string{"{}", "{", "null", "{\"version\":2}", "{\"shell\":true}", "{}{}"} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Error("invalid JSON configuration accepted")
		}
	}
}
func TestActionBoundaries(t *testing.T) {
	for _, a := range []Action{{Website, "file:///C:/Windows/"}, {Website, "https://bad host/"}, {Website, "https://x@y.example"},
		{Executable, "bad.exe"}, {Executable, "C:/safe.exe --more"}, {Executable, "C:/tests/script.bat"},
		{File, "//server/a/b.txt"}, {File, "C:/file.txt:ads"}, {File, "C:/a\x00b"},
		{Text, strings.Repeat("x", 8193)}, {"shell", "cmd"}} {
		if a.Validate() == nil {
			t.Errorf("accepted invalid %s", a.Type)
		}
	}
	for _, a := range []Action{{Text, "Ω🌍\t"}, {Website, "https://example.org/"}, {File, "C:/A B/file.txt"}, {Executable, "C:/A B/ok.EXE"}} {
		if err := a.Validate(); err != nil {
			t.Error(err)
		}
	}
}
func FuzzParse(f *testing.F) {
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := Parse(data)
		if err == nil {
			_ = d.Layout()
		}
	})
}
