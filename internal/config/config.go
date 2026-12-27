// Package config validates the local trust boundary before any server starts.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type Kind string

const DefaultPort = 8768

const (
	StoreApp   Kind = "store-app"
	Website    Kind = "website"
	Executable Kind = "executable"
	File       Kind = "file"
	Text       Kind = "text"
	HomeAction Kind = "home"
)

type Action struct {
	Type  Kind   `json:"type"`
	Value string `json:"value"`
}
type Button struct {
	Glyph       string   `json:"glyph,omitempty"`
	PressEffect string   `json:"pressEffect,omitempty"`
	Picture     *Picture `json:"picture,omitempty"`
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
}
type Macro struct {
	Button
	Action Action `json:"action"`
}
type Deck struct {
	PressEffect string            `json:"pressEffect,omitempty"`
	Tabs        []Tab             `json:"tabs,omitempty"`
	Markets     *MarketSettings   `json:"markets,omitempty"`
	Images      map[string]string `json:"images,omitempty"`
	Version     int               `json:"version"`
	Port        int               `json:"port"`
	Live        bool              `json:"live"`
	Timeout     int               `json:"timeoutMs"`
	Workers     int               `json:"workers"`
	Profile     string            `json:"profile"`
	Macros      []Macro           `json:"macros"`
	Slots       []string          `json:"slots"`
	Display     *Display          `json:"display,omitempty"`
	Home        *Home             `json:"home,omitempty"`
}

var validID = regexp.MustCompile("^[a-z][a-z0-9-]{0,39}$")
var color = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
var icons = map[string]bool{"mail": true, "file-text": true, "sheet": true, "presentation": true, "graduation-cap": true, "brain": true, "code-xml": true, "orbit": true, "play": true, "chess-knight": true, "keyboard": true, "chart": true, "folder": true, "globe": true, "app": true, "text": true}

func (a Action) Validate() error {
	v := a.Value
	if v == "" || strings.ContainsRune(v, 0) || len(utf16.Encode([]rune(v))) > 8192 {
		return errors.New("invalid or empty action value")
	}
	switch a.Type {
	case HomeAction:
		return ValidateCommand(v, true)
	case StoreApp:
		if v != "OpenAI.Codex_2p2nqsd0c76g0!App" && v != "SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify" {
			return errors.New("unknown Store app")
		}
	case Text:
	case Website:
		u, err := url.ParseRequestURI(v)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(v, "\\\"") || strings.IndexFunc(v, unicode.IsSpace) >= 0 {
			return errors.New("expected an absolute HTTP(S) URL")
		}
	case File, Executable:
		if !filepath.IsAbs(v) || len(filepath.VolumeName(v)) != 2 || strings.ContainsAny(v[2:], ":\"<>|*?\r\n") || (a.Type == Executable && !strings.EqualFold(filepath.Ext(v), ".exe")) {
			return errors.New("expected an absolute local path without arguments")
		}
	default:
		return errors.New("unsupported action type")
	}
	return nil
}

func (d Deck) Validate() error {
	if err := d.switches(); err != nil {
		return err
	}
	if err := d.validateImages(); err != nil {
		return err
	}
	if err := d.validateOptions(); err != nil {
		return err
	}
	if !validEffect(d.PressEffect) {
		return errors.New("invalid shortcut animation")
	}
	if d.Version != 1 || d.Port < 1024 || d.Port > 65535 || d.Workers < 1 || d.Workers > 8 || d.Timeout < 100 || d.Timeout > 30000 || len(d.Macros) > 128 || !title(d.Profile) {
		return errors.New("check version, port, workers, timeoutMs, profile and slot count")
	}
	ids := make(map[string]bool)
	for i, m := range d.Macros {
		if !(Part{Glyph: m.Glyph}).valid() || !validEffect(m.PressEffect) || !validID.MatchString(m.ID) || ids[m.ID] || !title(m.Label) || !icons[m.Icon] || !color.MatchString(m.Color) {
			return fmt.Errorf("macro %d has invalid presentation or duplicate ID", i+1)
		}
		if err := m.Action.Validate(); err != nil {
			return fmt.Errorf("%s: %w", m.ID, err)
		}
		ids[m.ID] = true
	}
	return d.validateTabs(ids)
}
func title(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 24 && strings.IndexFunc(s, unicode.IsControl) < 0
}

func Read(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if int64(len(data)) > max || !utf8.Valid(data) {
		return nil, errors.New("oversized or invalid UTF-8 file")
	}
	return bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), err
}
func Parse(data []byte) (Deck, error) {
	var d Deck
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return d, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return d, errors.New("trailing data")
	}
	return d, d.Validate()
}

// Layout is the public projection. Only the local settings endpoint needs action values.
func (d Deck) Layout() []*Button {
	return d.layout(d.Slots)
}
func (d Deck) layout(slots []string) []*Button {
	index := map[string]*Button{StockSlot: {ID: StockSlot, Label: "Stocks", Icon: "chart", Color: "#81dac4"}}
	for i := range d.Macros {
		m := &d.Macros[i]
		index[m.ID] = &m.Button
	}
	buttons := make([]*Button, len(slots))
	for i, id := range slots {
		buttons[i] = index[id]
	}
	return buttons
}
