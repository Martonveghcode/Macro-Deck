// Package assets combines the built-in dashboard with on-demand background files.
package assets

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// Files nested under assets/backgrounds are deliberately excluded.
//
//go:embed web/dist/index.html web/dist/assets/*.js web/dist/assets/*.css web/dist/assets/keepalive-*.mp4
var web embed.FS

//go:embed web/dist/backgrounds.json
var manifest []byte

//go:embed config/deck.json
var Default []byte

type dashboard struct {
	fs.FS
	dir   string
	files map[string]string
}

func Dashboard() (fs.FS, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	ui, err := fs.Sub(web, "web/dist")
	if err != nil {
		return nil, err
	}
	d := &dashboard{FS: ui, dir: filepath.Join(filepath.Dir(exe), "backgrounds")}
	if err = json.Unmarshal(manifest, &d.files); err != nil {
		return nil, err
	}
	return d, nil
}

// Only the exact JS and CSS generated with this executable can run on its
// authenticated origin. Serve the verified bytes, never reopen the file.
func (d *dashboard) Open(name string) (fs.File, error) {
	digest, external := d.files[name]
	if !external {
		return d.FS.Open(name)
	}
	f, err := os.OpenInRoot(d.dir, path.Base(name))
	if err != nil {
		return nil, fs.ErrNotExist
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, fs.ErrNotExist
	}
	data, err := io.ReadAll(io.LimitReader(f, 1<<20+1))
	sum := sha256.Sum256(data)
	if err != nil || int64(len(data)) != info.Size() || hex.EncodeToString(sum[:]) != digest {
		return nil, fs.ErrNotExist
	}
	return &backgroundFile{bytes.NewReader(data), info}, nil
}

type backgroundFile struct {
	*bytes.Reader
	info fs.FileInfo
}

func (f *backgroundFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (*backgroundFile) Close() error                 { return nil }
