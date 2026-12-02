package canvas

import (
	"bytes"
	"image"
	stdclr "image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/twenty-III/gort/color"
)

type Image struct {
	Width  int
	Height int

	buf *image.NRGBA
}

func NewImage(width, height int) *Image {
	return &Image{
		Width:  width,
		Height: height,
		buf:    image.NewNRGBA(image.Rect(0, 0, width, height)),
	}
}

func (i *Image) Dimensions() (width int, height int) {
	return i.Width, i.Height
}

func (i *Image) Set(x, y int, c color.Color) {
	i.buf.SetNRGBA(x, y, stdclr.NRGBA{
		R: toByte(c.R),
		G: toByte(c.G),
		B: toByte(c.B),
		A: 255,
	})
}

func (i *Image) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, i.buf); err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func toByte(v float64) uint8 {
	return uint8(255.999 * max(0, min(1, v)))
}
