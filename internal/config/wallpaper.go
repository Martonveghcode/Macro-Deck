package config

import (
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Only the settings editor and the local profile need filesystem paths.
type PhotoSource struct {
	ID   string `json:"id"`
	Path string `json:"path,omitempty"`
}

type Scene struct {
	At      string     `json:"at"`
	Name    string     `json:"name"`
	Color   string     `json:"color"`
	Options *Wallpaper `json:"options"`
}
type Wallpaper struct {
	Scenes      []Scene      `json:"scenes,omitempty"`
	Rotation    string       `json:"rotation,omitempty"`
	Every       int          `json:"every,omitempty"`
	Fade        *float64     `json:"fade,omitempty"`
	Zoom        int          `json:"zoom,omitempty"`
	ZoomSeconds int          `json:"zoomSeconds,omitempty"`
	Mode        string       `json:"mode"`
	Dim         int          `json:"dim"`
	TileOpacity int          `json:"tileOpacity"`
	Image       *PhotoSource `json:"image,omitempty"`
	Folder      *PhotoSource `json:"folder,omitempty"`
	Interval    int          `json:"interval"`
	Shuffle     bool         `json:"shuffle"`
	Fit         string       `json:"fit"`
	Rain        Pattern      `json:"rain"`
	Embers      Pattern      `json:"embers"`
	Stars       Pattern      `json:"stars"`
	Rings       struct {
		Colors []string `json:"colors"`
		Size   int      `json:"size"`
		Speed  float64  `json:"speed"`
	} `json:"rings"`
	ASCII struct {
		Colors           []string `json:"colors"`
		Speed            float64  `json:"speed"`
		Shape            string   `json:"shape"`
		ClickEffect      string   `json:"clickEffect"`
		CellSize         int      `json:"cellSize"`
		Density          float64  `json:"density"`
		Characters       string   `json:"characters"`
		MouseInteraction bool     `json:"mouseInteraction"`
	} `json:"ascii"`
	Heat struct {
		Colors    []string `json:"colors"`
		Speed     float64  `json:"speed"`
		EchoSpeed *float64 `json:"echoSpeed,omitempty"`
		Source    string   `json:"source"`
		Spread    float64  `json:"spread"`
		Spacing   float64  `json:"spacing"`
		Heat      float64  `json:"heat"`
		// Missing values use the renderer defaults. An explicit zero disables grain.
		Noise     *int  `json:"noise,omitempty"`
		EchoNoise *int  `json:"echoNoise,omitempty"`
		ClickWave *bool `json:"clickWave,omitempty"`
		PressOnly bool  `json:"pressOnly"`
	} `json:"heat"`
	Liquid struct {
		Colors      []string `json:"colors"`
		AutoSpeed   float64  `json:"autoSpeed"`
		ClickBurst  *bool    `json:"clickBurst,omitempty"`
		MouseForce  float64  `json:"mouseForce"`
		CursorSize  int      `json:"cursorSize"`
		Persistence float64  `json:"persistence"`
		PressOnly   bool     `json:"pressOnly"`
	} `json:"liquid"`
	Snow struct {
		Enabled          bool    `json:"enabled"`
		Foreground       int     `json:"foreground"`
		Color            string  `json:"color"`
		Variant          string  `json:"variant"`
		Speed            float64 `json:"speed"`
		Wind             float64 `json:"wind"`
		Density          float64 `json:"density"`
		FlakeSize        float64 `json:"flakeSize"`
		PixelSize        int     `json:"pixelSize"`
		Glow             float64 `json:"glow"`
		Accumulate       bool    `json:"accumulate"`
		MouseInteraction bool    `json:"mouseInteraction"`
	} `json:"snow"`
}

type Pattern struct {
	Colors   []string `json:"colors"`
	Original bool     `json:"original,omitempty"`
	Speed    float64  `json:"speed"`
	Count    int      `json:"count"`
	Angle    int      `json:"angle"`
}

func (d *Display) Public() *Display {
	if d == nil || d.Wallpaper == nil {
		return d
	}
	view, w := *d, *d.Wallpaper
	if w.Image != nil {
		w.Image = &PhotoSource{ID: w.Image.ID}
	}
	if w.Folder != nil {
		w.Folder = &PhotoSource{ID: w.Folder.ID}
	}
	w.Scenes = slices.Clone(w.Scenes)
	for i, s := range w.Scenes {
		w.Scenes[i].Options = (&Display{Wallpaper: s.Options}).Public().Wallpaper
	}
	view.Wallpaper = &w
	return &view
}

var sourceID = regexp.MustCompile("^[a-zA-Z0-9_-]{16,64}$")

func IsImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpeg", ".jpg", ".png", ".gif", ".webp", ".bmp", ".avif":
		return true
	}
	return false
}

func palette(colors []string, n int) bool {
	if len(colors) != n {
		return false
	}
	for _, c := range colors {
		if !color.MatchString(c) {
			return false
		}
	}
	return true
}

func (w *Wallpaper) validate() error {
	if w == nil {
		return nil
	}
	if len(w.Scenes) > 24 || !slices.Contains([]string{"", "manual", "daily", "interval"}, w.Rotation) || w.Rotation == "interval" && (w.Every < 1 || w.Every > 86400) || w.Fade != nil && (*w.Fade < 0 || *w.Fade > 30) || w.Zoom < 0 || w.Zoom > 100 || w.ZoomSeconds < 0 || w.ZoomSeconds > 86400 {
		return errors.New("invalid background transitions")
	}
	times := map[string]bool{}
	for _, s := range w.Scenes {
		if !validTime(s.At) || !title(s.Name) || !color.MatchString(s.Color) || w.Rotation == "daily" && times[s.At] || s.Options == nil || len(s.Options.Scenes) > 0 {
			return errors.New("check background names and switch times")
		}
		times[s.At] = true
		if err := s.Options.validate(); err != nil {
			return err
		}
	}
	if !slices.Contains([]string{"solid", "image", "folder", "rain", "rings", "embers", "stars", "ascii", "heat", "liquid"}, w.Mode) ||
		w.Dim < 0 || w.Dim > 100 || w.TileOpacity < 0 || w.TileOpacity > 100 ||
		w.Interval < 1 || w.Interval > 86400 || !slices.Contains([]string{"cover", "contain", "fill"}, w.Fit) {
		return errors.New("invalid background settings")
	}
	for _, src := range []*PhotoSource{w.Image, w.Folder} {
		if src != nil && (!sourceID.MatchString(src.ID) || (Action{Type: File, Value: src.Path}).Validate() != nil) {
			return errors.New("invalid background selection")
		}
	}
	if w.Image != nil && !IsImage(w.Image.Path) || w.Image != nil && w.Folder != nil && w.Image.ID == w.Folder.ID {
		return errors.New("invalid background image")
	}
	if w.Mode == "image" && w.Image == nil || w.Mode == "folder" && w.Folder == nil {
		return errors.New("choose a background image or folder first")
	}
	for i, p := range []Pattern{w.Rain, w.Embers, w.Stars} {
		if !palette(p.Colors, i+1) || p.Speed < 0 || p.Speed > 5 || p.Count < 1 || p.Count > 12 || p.Angle < -180 || p.Angle > 180 {
			return errors.New("invalid background pattern")
		}
	}
	if r := w.Rings; !palette(r.Colors, 3) || r.Size < 16 || r.Size > 240 || r.Speed < 0 || r.Speed > 5 {
		return errors.New("invalid circle pattern")
	}
	if a := w.ASCII; !palette(a.Colors, 4) || a.Speed < 0 || a.Speed > 5 || a.CellSize < 6 || a.CellSize > 64 ||
		a.Density < 0 || a.Density > 1 || len(a.Characters) > 256 ||
		!slices.Contains([]string{"horizon", "pinch", "rise", "eclipse"}, a.Shape) ||
		!slices.Contains([]string{"wave", "burst", "none"}, a.ClickEffect) {
		return errors.New("invalid ASCII gradient")
	}
	if h := w.Heat; !palette(h.Colors, 5) || h.Speed < -5 || h.Speed > 5 || h.Spread < 0.1 || h.Spread > 6 ||
		(h.EchoSpeed != nil && (*h.EchoSpeed < -5 || *h.EchoSpeed > 5)) ||
		h.Spacing < 0.2 || h.Spacing > 4 || h.Heat < 0 || h.Heat > 4 ||
		(h.Noise != nil && (*h.Noise < 0 || *h.Noise > 100)) ||
		(h.EchoNoise != nil && (*h.EchoNoise < 0 || *h.EchoNoise > 100)) ||
		!slices.Contains([]string{"bottom", "top", "left", "right", "center"}, h.Source) {
		return errors.New("invalid heatwave settings")
	}
	if l := w.Liquid; !palette(l.Colors, 3) || l.AutoSpeed < 0 || l.AutoSpeed > 5 || l.MouseForce < 0 || l.MouseForce > 100 ||
		l.CursorSize < 4 || l.CursorSize > 600 || l.Persistence < 0 || l.Persistence > 1 {
		return errors.New("invalid liquid settings")
	}
	if s := w.Snow; !color.MatchString(s.Color) || s.Foreground < 0 || s.Foreground > 100 ||
		s.Speed < -5 || s.Speed > 5 || s.Density < 0 || s.Density > 1 || s.Wind < -2 || s.Wind > 2 || s.FlakeSize < 0 || s.FlakeSize > 2 ||
		s.PixelSize < 1 || s.PixelSize > 12 || s.Glow < 0 || s.Glow > 3 ||
		!slices.Contains([]string{"snowflake", "round", "square"}, s.Variant) {
		return errors.New("invalid snow settings")
	}
	return nil
}
