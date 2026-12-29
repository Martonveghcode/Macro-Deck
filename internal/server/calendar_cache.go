package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	ical "github.com/emersion/go-ical"
	"macrodeck/internal/config"
	"macrodeck/internal/secret"
)

func loadCalendarCache(path, purpose string, value any) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	protected, err := io.ReadAll(io.LimitReader(file, secret.CacheLimit+65537))
	if err != nil {
		return false
	}
	raw, err := secret.ProtectCache(protected, purpose, false)
	defer clear(raw)
	return err == nil && json.Unmarshal(raw, value) == nil
}

func saveCalendarCache(path, purpose string, value any) {
	raw, err := json.Marshal(value)
	defer clear(raw)
	if err == nil {
		var protected []byte
		protected, err = secret.ProtectCache(raw, purpose, true)
		if err == nil {
			err = config.Replace(path, protected)
		}
	}
	if err != nil {
		slog.Warn("Could not save calendar cache", "error", err)
	}
}

// The feed address is part of the cache identity without being stored in the filename.
func icalCachePath(profile, link string) string {
	id := sha256.Sum256([]byte(link))
	return profile + "." + hex.EncodeToString(id[:]) + ".cache.dpapi"
}

const icalCachePurpose = "MacroDeck iCal cache"

type savedICalFeed struct {
	Updated time.Time
	Data    []byte
}

func loadICalFeed(profile, link string) (*ical.Calendar, time.Time) {
	var saved savedICalFeed
	path := icalCachePath(profile, link)
	if !loadCalendarCache(path, icalCachePurpose+filepath.Base(path), &saved) {
		return nil, time.Time{}
	}
	defer clear(saved.Data)
	feed, err := ical.NewDecoder(bytes.NewReader(saved.Data)).Decode()
	if err != nil || saved.Updated.IsZero() {
		return nil, time.Time{}
	}
	return feed, saved.Updated
}

func saveICalFeed(profile, link string, data []byte, updated time.Time) {
	path := icalCachePath(profile, link)
	saveCalendarCache(path, icalCachePurpose+filepath.Base(path), savedICalFeed{updated, data})
}
