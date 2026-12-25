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
	if d.Live || len(d.Macros) != 12 || d.Slots[12] != "" {
		t.Fatal("wrong shipping defaults")
	}
	pub, _ := json.Marshal(d.Layout())
	for _, m := range d.Macros {
		if strings.Contains(string(pub), m.Action.Value) {
			t.Fatal("value disclosed")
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
