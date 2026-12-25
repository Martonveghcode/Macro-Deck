package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Replace writes and syncs a complete sibling before publishing it.
func Replace(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".deck-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func Save(path string, d Deck) error {
	if err := d.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if len(data)+1 > 2<<20 {
		return errors.New("configuration exceeds the startup size limit")
	}
	return Replace(path, append(data, '\n'))
}
