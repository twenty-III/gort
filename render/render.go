package render

import (
	"errors"
	"math"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world"
)

type Render struct {
	width   int
	height  int
	samples int
}

func New(opts ...Option) (*Render, error) {
	r := &Render{
		width:   1920,
		height:  1080,
		samples: 5,
	}

	if err := r.Update(opts...); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Render) Update(opts ...Option) error {
	if r == nil {
		return errors.New("render cannot be nil")
	}

	next := *r

	for _, opt := range opts {
		if opt != nil {
			opt(&next)
		}
	}

	if err := next.validate(); err != nil {
		return err
	}

	*r = next

	return nil
}

func (r *Render) Render(w *world.World, c *camera.Camera) *Image {
	if r == nil || c == nil || r.validate() != nil {
		return NewImage(0, 0)
	}

	img := NewImage(r.width, r.height)
	vp := c.View(r.width, r.height)
	invsamples := 1 / float64(r.samples)

	for y := range r.height {
		for x := range r.width {
			pixClr := color.Black
			for sy := range r.samples {
				for sx := range r.samples {
					ox := float64(x) - 0.5 + float64(sx)*invsamples
					oy := float64(y) - 0.5 + float64(sy)*invsamples

					ray := vp.Ray(ox, oy)
					pixClr = pixClr.Add(rayColor(ray, w))
				}
			}
			img.Set(x, y, pixClr.Scale(invsamples*invsamples))
		}
	}

	return img
}

func (r *Render) validate() error {
	if r == nil {
		return errors.New("render cannot be nil")
	}

	if r.width <= 0 || r.height <= 0 {
		return errors.New("render size must be > 0")
	}

	if r.samples < 1 {
		return errors.New("render samples must be >= 1")
	}

	return nil
}

func rayColor(ray geom.Ray, w *world.World) color.Color {
	if hr, ok := w.Hit(ray, geom.NewInterval(0.001, math.Inf(1))); ok {
		return color.RGB(hr.Normal.X+1, hr.Normal.Y+1, hr.Normal.Z+1).Scale(0.5)
	}

	return w.Background(ray)
}
