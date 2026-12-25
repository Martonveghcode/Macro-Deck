package config

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
)

type Picture struct {
	Data string `json:"data"`
	Zoom int    `json:"zoom"`
	Size int    `json:"size"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

func validPicture(v string) bool {
	raw, ok := strings.CutPrefix(v, "data:image/webp;base64,")
	if !ok || len(raw) > 96*1024 {
		return false
	}
	b, err := base64.StdEncoding.Strict().DecodeString(raw)
	return err == nil && len(b) > 20 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" && string(b[12:15]) == "VP8" && int(binary.LittleEndian.Uint32(b[4:8])) == len(b)-8
}
func (d Deck) validateImages() error {
	for name, image := range d.Images {
		if !title(name) || !validPicture(image) {
			return errors.New("invalid image in icon library")
		}
	}
	for _, m := range d.Macros {
		p := m.Picture
		if p != nil && (!validPicture(p.Data) || p.Zoom < 25 || p.Zoom > 400 || p.Size < 50 || p.Size > 200 || p.X < -100 || p.X > 100 || p.Y < -100 || p.Y > 100) {
			return errors.New("invalid icon image or framing")
		}
	}
	return nil
}
