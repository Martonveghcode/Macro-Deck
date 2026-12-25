package keyweft

import (
	"encoding/json"
	"macrodeck/internal/config"
	"os"
	"reflect"
	"testing"
)

func TestBothLayers(t *testing.T) {
	raw, err := os.ReadFile("../../tests/fixtures/keyweft.json")
	if err != nil {
		t.Fatal(err)
	}
	picks := MainSelection()[:4]
	for i := range picks {
		picks[i].Scan = uint16(10 + i)
	}
	picks[3].Scan = 10
	picks[3].Shifted = true
	d, err := Import(raw, picks)
	if err != nil {
		t.Fatal(err)
	}
	if d.Profile != "Fixture" || d.Live || d.Macros[3].Action.Value != "café 🌍" {
		t.Fatal("wrong profile/layer or text changed")
	}
	for i, typ := range []config.Kind{config.Website, config.Executable, config.File, config.Text} {
		if d.Macros[i].Action.Type != typ {
			t.Fatal("wrong type")
		}
	}
	picks[3].Shifted = false
	if _, err = Import(raw, picks); err == nil {
		t.Error("duplicate accepted")
	}
	for _, bad := range []string{"{}", "null", "{", "{\"version\":1,\"active\":8,\"profiles\":[]}"} {
		if _, err = Import([]byte(bad), picks); err == nil {
			t.Error("invalid profile")
		}
	}
}
func TestActualBackup(t *testing.T) {
	path := os.Getenv("KEYWEFT_BACKUP")
	if path == "" {
		t.Skip("set KEYWEFT_BACKUP to verify the original locally")
	}
	raw, err := config.Read(path, 8<<20)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Import(raw, MainSelection())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../config/deck.json")
	if err != nil {
		t.Fatal(err)
	}
	var want config.Deck
	if err = json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("deck differs from selected KeyWeft bindings")
	}
}
