package media

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestAlbumBounds(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 300))
	white := image.NewUniform(color.White)
	square := image.Rect(33, 0, 267, 234)
	draw.Draw(img, square, white, image.Point{}, draw.Src)
	if albumBounds(img) != img.Bounds() {
		t.Fatal("cropped normal cover")
	}
	draw.Draw(img, image.Rect(55, 255, 245, 273), white, image.Point{}, draw.Src)
	if albumBounds(img) != square {
		t.Fatal("footer still visible")
	}
	if coverJPEG([]byte("not an image")) != "" {
		t.Fatal("invalid cover")
	}
}
