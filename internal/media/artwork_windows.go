package media

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/jpeg"
	_ "image/png"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	streamReady = guid("3dddecf4-1d39-58e8-83b1-dbed541c7f35")
	iidStream   = guid("0000000c-0000-0000-c000-000000000046")
	asStream    = windows.NewLazySystemDLL("shcore.dll").NewProc("CreateStreamOverRandomAccessStream")
)

// Get the thumbnail supplied by the active Windows media session. No web lookup.
func artwork(ctx context.Context, props *object) string {
	ref, err := props.get(15) // IGlobalSystemMediaTransportControlsSessionMediaProperties.Thumbnail
	if err != nil || ref == nil {
		return ""
	}
	defer ref.release()
	random, err := await[*object](ctx, ref, 6, streamReady)
	if err != nil || random == nil {
		return ""
	}
	defer random.release()
	var stream *object
	hr, _, _ := asStream.Call(uintptr(unsafe.Pointer(random)), uintptr(unsafe.Pointer(&iidStream)), uintptr(unsafe.Pointer(&stream)))
	if check(hr) != nil || stream == nil {
		return ""
	}
	defer stream.release()
	var payload bytes.Buffer
	buf := make([]byte, 32<<10)
	for payload.Len() <= 4<<20 && ctx.Err() == nil {
		var n uint32
		if stream.call(3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n))) != nil || n > uint32(len(buf)) {
			return ""
		}
		if n == 0 {
			return coverJPEG(payload.Bytes())
		}
		payload.Write(buf[:n])
	}
	return ""
}

func coverJPEG(data []byte) string {
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width > 4096 || c.Height > 4096 {
		return ""
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	// Keep the SSE snapshot small even for original-resolution covers.
	bounds := albumBounds(src)
	side := bounds.Dx()
	size := min(side, 288)
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dst.Set(x, y, src.At(bounds.Min.X+x*side/size, bounds.Min.Y+y*side/size))
		}
	}
	var b bytes.Buffer
	if jpeg.Encode(&b, dst, &jpeg.Options{Quality: 86}) != nil {
		return ""
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// Some Spotify desktop sessions provide a 300px tile containing a 234px
// square at the top and a separate white-on-black source label below it.
// Check both margins, the separator and footer before using this framing.
func albumBounds(img image.Image) image.Rectangle {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	n := min(w, h)
	x, y := (w-n)/2, (h-n)/2
	normal := image.Rect(x, y, x+n, y+n).Add(b.Min)
	if w != h || w < 100 {
		return normal
	}
	bright := func(x, y int) uint32 { r, g, b, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA(); return max(r, g, b) >> 8 }
	inset := (w*11 + 50) / 100
	side := w - 2*inset
	for j := 0; j < side; j += 4 {
		if bright(inset/2, j) > 16 || bright(w-inset/2, j) > 16 {
			return normal
		}
	}
	for i := 0; i < w; i += 3 {
		if bright(i, side+w/60) > 16 {
			return normal
		}
	}
	white, dark, total := 0, 0, 0
	for j := side + w/25; j < h; j += 2 {
		for i := 0; i < w; i += 2 {
			v := bright(i, j)
			total++
			if v > 228 {
				white++
			}
			if v < 16 {
				dark++
			}
		}
	}
	if white*20 < total || dark*2 < total {
		return normal
	}
	return image.Rect(inset, 0, w-inset, side).Add(b.Min)
}
