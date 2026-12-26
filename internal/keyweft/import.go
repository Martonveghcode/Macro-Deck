// Package keyweft imports selected bindings only. It never writes to the source.
package keyweft

import (
	"encoding/json"
	"errors"
	"fmt"
	"macrodeck/internal/config"
	"slices"
)

type Layer struct{ Bindings map[uint16]config.Action }
type Profile struct {
	Name string
	Layer
	Hypershift Layer
}
type Backup struct {
	Version  int
	Active   *int
	Profiles []Profile
}
type Pick struct {
	Scan    uint16
	Shifted bool
	Button  config.Button
}

func Import(data []byte, picks []Pick) (config.Deck, error) {
	var b Backup
	var d config.Deck
	if err := json.Unmarshal(data, &b); err != nil {
		return d, err
	}
	if b.Version != 1 || b.Active == nil || *b.Active < 0 || *b.Active >= len(b.Profiles) || len(picks) > 16 {
		return d, errors.New("invalid KeyWeft version, profile or selection")
	}
	p := b.Profiles[*b.Active]
	d = config.Deck{Version: 1, Port: config.DefaultPort, Workers: 3, Timeout: 5000, Profile: p.Name, Slots: make([]string, 16)}
	seen := map[config.Action]bool{}
	for i, x := range picks {
		layer := p.Layer
		if x.Shifted {
			layer = p.Hypershift
		}
		a, ok := layer.Bindings[x.Scan]
		if !ok || seen[a] {
			return d, fmt.Errorf("missing or duplicate binding %d", x.Scan)
		}
		seen[a] = true
		d.Macros = append(d.Macros, config.Macro{Button: x.Button, Action: a})
		d.Slots[i] = x.Button.ID
	}
	return d, d.Validate()
}

// Selection accepts an explicit list of scan codes. In automatic mode only
// websites and local apps are eligible. Text and shifted bindings require opt-in.
func Selection(raw []byte, scans []uint16) ([]Pick, error) {
	var b Backup
	if json.Unmarshal(raw, &b) != nil || b.Active == nil || *b.Active < 0 || *b.Active >= len(b.Profiles) {
		return nil, errors.New("invalid KeyWeft profile")
	}
	bindings := b.Profiles[*b.Active].Bindings
	if len(scans) == 0 {
		for scan, a := range bindings {
			if (a.Type == config.Website || a.Type == config.Executable) && a.Validate() == nil {
				scans = append(scans, scan)
			}
		}
		slices.Sort(scans)
	}
	var picks []Pick
	seen := map[config.Action]bool{}
	for _, scan := range scans {
		a, ok := bindings[scan]
		if !ok {
			return nil, fmt.Errorf("unknown scan %d", scan)
		}
		if seen[a] {
			continue
		}
		seen[a] = true
		icon := map[config.Kind]string{config.Website: "globe", config.Executable: "app", config.File: "folder", config.Text: "text"}[a.Type]
		picks = append(picks, Pick{Scan: scan, Button: config.Button{ID: fmt.Sprintf("key-%d", scan), Label: fmt.Sprintf("Key %d", scan), Icon: icon, Color: "#78e1c4"}})
		if len(picks) == 16 {
			break
		}
	}
	if len(picks) == 0 {
		return nil, errors.New("no eligible bindings")
	}
	return picks, nil
}
