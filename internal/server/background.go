package server

import (
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strconv"

	"macrodeck/internal/config"
	native "macrodeck/internal/windows"
)

// Resolve only a saved source or a pending selection from the native picker.
// Callers hold the editor lock. Filesystem work happens after releasing it.
func (e *Editor) photo(id string) config.Action {
	if d := e.deck.Display; d != nil && d.Wallpaper != nil {
		for _, s := range d.Wallpaper.Scenes {
			if src := s.Options.Image; src != nil && src.ID == id {
				return config.Action{Type: native.BackgroundImage, Value: src.Path}
			}
			if src := s.Options.Folder; src != nil && src.ID == id {
				return config.Action{Type: native.BackgroundFolder, Value: src.Path}
			}
		}
		if src := d.Wallpaper.Image; src != nil && src.ID == id {
			return config.Action{Type: native.BackgroundImage, Value: src.Path}
		}
		if src := d.Wallpaper.Folder; src != nil && src.ID == id {
			return config.Action{Type: native.BackgroundFolder, Value: src.Path}
		}
	}
	return e.photos[id]
}

func (e *Editor) approvedPhotos(w *config.Wallpaper) bool {
	if w == nil {
		return true
	}
	for _, s := range w.Scenes {
		if !e.approvedPhotos(s.Options) {
			return false
		}
	}
	matches := func(source *config.PhotoSource, kind config.Kind) bool {
		return source == nil || e.photo(source.ID) == (config.Action{Type: kind, Value: source.Path})
	}
	return matches(w.Image, native.BackgroundImage) && matches(w.Folder, native.BackgroundFolder)
}

func (e *Editor) selectPhoto(w http.ResponseWriter, kind config.Kind, path string) {
	if path == "" {
		reply(w, 200, nil)
		return
	}
	action := config.Action{Type: kind, Value: path}
	f, count, err := openPhoto(action, 0)
	if err != nil && count <= 1 {
		http.Error(w, "Choose a readable picture or a folder containing pictures.", 400)
		return
	}
	if f != nil {
		f.Close()
	}
	src := config.PhotoSource{ID: rand.Text(), Path: path}
	e.mu.Lock()
	if e.photos == nil || len(e.photos) >= 128 {
		e.photos = make(map[string]config.Action)
	}
	e.photos[src.ID] = action
	e.mu.Unlock()
	reply(w, 200, src)
}

// The browser gives an index, never a filename. Re-list to pick up additions
// and removals during a slideshow, keeping nested folders and links out.
func openPhoto(a config.Action, index int) (*os.File, int, error) {
	if a.Type == native.BackgroundImage && config.IsImage(a.Value) {
		f, err := os.Open(a.Value)
		return f, 1, err
	}
	if a.Type != native.BackgroundFolder {
		return nil, 0, os.ErrNotExist
	}
	root, err := os.OpenRoot(a.Value)
	if err != nil {
		return nil, 0, err
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, 0, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Type().IsRegular() && config.IsImage(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return nil, 0, errors.New("no pictures")
	}
	f, err := root.Open(names[index%len(names)])
	return f, len(names), err
}

func (e *Editor) background(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || index < 0 {
		http.NotFound(w, r)
		return
	}
	e.mu.Lock()
	source := e.photo(r.PathValue("id"))
	e.mu.Unlock()
	file, count, err := openPhoto(source, index)
	w.Header().Set("X-Image-Count", strconv.Itoa(count))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	var buf [512]byte
	n, _ := file.ReadAt(buf[:], 0)
	mime := http.DetectContentType(buf[:n])
	if n >= 12 && string(buf[4:8]) == "ftyp" && (string(buf[8:12]) == "avif" || string(buf[8:12]) == "avis") {
		mime = "image/avif"
	}
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp", "image/avif":
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		_, _ = io.Copy(w, file)
	default:
		http.Error(w, "Unsupported picture", http.StatusUnsupportedMediaType)
	}
}
