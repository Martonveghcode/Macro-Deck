package assets

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"testing"
)

func TestExternalBackgrounds(t *testing.T) {
	var files map[string]string
	if err := json.Unmarshal(manifest, &files); err != nil || len(files) == 0 {
		t.Fatal("missing renderer manifest", err)
	}
	root := t.TempDir()
	ui, err := Dashboard()
	if err != nil {
		t.Fatal(err)
	}
	d := ui.(*dashboard)
	d.dir = root
	for name := range files {
		if _, err := web.Open("web/dist/" + name); err == nil {
			t.Fatalf("%s was embedded", name)
		}
		if _, err := d.Open(name); err == nil {
			t.Fatal("missing file was served")
		}
		built, err := os.ReadFile(filepath.FromSlash("web/dist/" + name))
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(root, path.Base(name))
		if err = os.WriteFile(target, built, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = fs.ReadFile(d, name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		built[0] ^= 1
		if err = os.WriteFile(target, built, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = d.Open(name); err == nil {
			t.Fatal("modified background file was served")
		}
	}
	if err = os.WriteFile(filepath.Join(root, "unlisted.js"), []byte("unlisted"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = d.Open("assets/backgrounds/unlisted.js"); err == nil {
		t.Fatal("unlisted file was served")
	}
	if _, err = fs.ReadFile(d, "index.html"); err != nil {
		t.Fatal("base dashboard unavailable", err)
	}
}
