package canvas

import (
	"bytes"
	"image"
	stdclr "image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/twenty-III/gort/internal/shared/color"
)

type Image struct {
	buf *image.NRGBA
}

func New(width, height int) *Image {
	return &Image{
		buf: image.NewNRGBA(image.Rect(0, 0, width, height)),
	}
}

func (img *Image) Set(x, y int, c color.Color) {
	img.buf.SetNRGBA(x, y, stdclr.NRGBA{
		R: toByte(c.R),
		G: toByte(c.G),
		B: toByte(c.B),
		A: 255,
	})
}

func (img *Image) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	var bbuf bytes.Buffer
	if err := png.Encode(&bbuf, img.buf); err != nil {
		return err
	}

	return os.WriteFile(path, bbuf.Bytes(), 0o644)
}

func toByte(v float64) uint8 {
	return uint8(255.999 * math.Max(0, math.Min(1, v)))
}
