package server

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"macrodeck/internal/config"
	native "macrodeck/internal/windows"
)

func TestBackgroundSelections(t *testing.T) {
	dir := t.TempDir()
	first := []byte("\x89PNG\r\n\x1a\nfirst")
	second := []byte("GIF89asecond")
	for name, data := range map[string][]byte{"a.PNG": first, "b.gif": second, "c.jpg": []byte("not an image"), "skip.txt": first} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "skip.png"), 0700); err != nil {
		t.Fatal(err)
	}
	ed := &Editor{}
	selectSource := func(kind config.Kind, path string) *config.PhotoSource {
		t.Helper()
		res := httptest.NewRecorder()
		ed.selectPhoto(res, kind, path)
		var source config.PhotoSource
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &source) != nil || source.ID == "" || source.Path != path {
			t.Fatal("invalid selection")
		}
		return &source
	}
	image := selectSource(native.BackgroundImage, filepath.Join(dir, "a.PNG"))
	folder := selectSource(native.BackgroundFolder, dir)
	w := &config.Wallpaper{Image: image, Folder: folder}
	if !ed.approvedPhotos(w) || ed.approvedPhotos(&config.Wallpaper{Image: folder}) ||
		ed.approvedPhotos(&config.Wallpaper{Folder: &config.PhotoSource{ID: folder.ID, Path: filepath.Dir(dir)}}) {
		t.Fatal("wrong permission for pending selection")
	}
	get := func(id, index string, status int, want []byte) {
		t.Helper()
		req := httptest.NewRequest("GET", "/", nil)
		req.SetPathValue("id", id)
		req.SetPathValue("index", index)
		res := httptest.NewRecorder()
		ed.background(res, req)
		if res.Code != status || want != nil && !bytes.Equal(res.Body.Bytes(), want) {
			t.Fatalf("background index %s gave %d %q", index, res.Code, res.Body.String())
		}
	}
	get(image.ID, "0", 200, first)
	get(folder.ID, "1", 200, second)
	get(folder.ID, "2", 415, nil)
	get(folder.ID, "3", 200, first)
	get(folder.ID, "-1", 404, nil)
	get("unknown", "0", 404, nil)
	ed.deck.Display = &config.Display{Wallpaper: w}
	clear(ed.photos)
	if !ed.approvedPhotos(w) {
		t.Fatal("saved source lost")
	}
	public := ed.deck.Display.Public().Wallpaper
	if public.Image.Path != "" || public.Folder.Path != "" || public.Image.ID != image.ID || public.Folder.ID != folder.ID || w.Folder.Path != dir {
		t.Fatal("public display should contain IDs only")
	}
	if err := os.Remove(filepath.Join(dir, "a.PNG")); err != nil {
		t.Fatal(err)
	}
	get(folder.ID, "0", 200, second)
	get(image.ID, "0", 404, nil)
}
