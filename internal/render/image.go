package render

import (
	"bytes"
	"image"
	stdclr "image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/twenty-III/gort/internal/color"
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

func (i *Image) Set(x, y int, c color.Color) {
	c = c.ToneMap().Gamma()
	i.buf.SetNRGBA(x, y, stdclr.NRGBA{
		R: uint8(math.Round(255 * c.R)),
		G: uint8(math.Round(255 * c.G)),
		B: uint8(math.Round(255 * c.B)),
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
