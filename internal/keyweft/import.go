// Package keyweft imports selected bindings only. It never writes to the source.
package keyweft

import (
	"encoding/json"
	"errors"
	"fmt"
	"macrodeck/internal/config"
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
	d = config.Deck{Version: 1, Port: 8765, Workers: 3, Timeout: 5000, Profile: p.Name, Slots: make([]string, 16)}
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

// MainSelection excludes personal text, scripts, calendar and task shortcuts.
func MainSelection() []Pick {
	makePick := func(scan uint16, id, label, icon, color string) Pick {
		return Pick{Scan: scan, Button: config.Button{ID: id, Label: label, Icon: icon, Color: color}}
	}
	return []Pick{
		makePick(337, "gmail", "Gmail", "mail", "#ff8986"),
		makePick(75, "docs", "Docs", "file-text", "#81afff"),
		makePick(77, "sheets", "Sheets", "sheet", "#6ddcb0"),
		makePick(76, "slides", "Slides", "presentation", "#ffcb70"),
		makePick(327, "classroom", "Classroom", "graduation-cap", "#68d9c6"),
		makePick(83, "anki", "Anki", "brain", "#c19afa"),
		makePick(73, "github", "GitHub", "code-xml", "#d6dcf3"),
		makePick(72, "zen", "Zen Browser", "orbit", "#fcad83"),
		makePick(339, "youtube", "YouTube", "play", "#ff777d"),
		makePick(79, "chess", "Chess.com", "chess-knight", "#b3dc80"),
		makePick(70, "monkeytype", "Monkeytype", "keyboard", "#ffce6d"),
		makePick(284, "finance", "Finance", "chart", "#ad9bff"),
	}
}
