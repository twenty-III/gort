package render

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

func (i *Image) Set(x, y int, c color.Color) {
	c = c.ToneMap()
	i.buf.SetNRGBA(x, y, stdclr.NRGBA{
		R: uint8(c.R),
		G: uint8(c.G),
		B: uint8(c.B),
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
