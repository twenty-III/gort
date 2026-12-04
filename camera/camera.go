package camera

import (
	"errors"
	"math"

	"github.com/twenty-III/gort/geom"
)

type Camera struct {
	position geom.Point3
	focus    float64
	vfov     float64
}

func New(opts ...Option) (*Camera, error) {
	c := &Camera{
		position: geom.NewPoint3(0, 0, 0),
		focus:    1,
		vfov:     90,
	}

	if err := c.Update(opts...); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Camera) Update(opts ...Option) error {
	if c == nil {
		return errors.New("camera cannot be nil")
	}

	next := *c

	for _, opt := range opts {
		if opt != nil {
			opt(&next)
		}
	}

	if err := next.validate(); err != nil {
		return err
	}

	*c = next

	return nil
}

func (c *Camera) View(width, height int) View {
	if c == nil || width <= 0 || height <= 0 || c.validate() != nil {
		return View{}
	}

	viewportHeight := 2 * math.Tan(geom.DegToRad(c.vfov)/2) * c.focus
	viewportWidth := viewportHeight * (float64(width) / float64(height))

	viewPortX := geom.NewVec3(viewportWidth, 0, 0)
	viewPortY := geom.NewVec3(0, -viewportHeight, 0)

	pixelDx := viewPortX.Scale(1.0 / float64(width))
	pixelDy := viewPortY.Scale(1.0 / float64(height))

	upperLeft := c.position.Move(
		geom.NewVec3(0, 0, -c.focus).
			Add(viewPortX.Scale(-0.5)).
			Add(viewPortY.Scale(-0.5)),
	)
	pixel00 := upperLeft.Move(
		pixelDx.Add(pixelDy).Scale(0.5),
	)

	return View{
		origin:  c.position,
		pixel00: pixel00,
		pixelDx: pixelDx,
		pixelDy: pixelDy,
	}
}

func (c *Camera) validate() error {
	if c == nil {
		return errors.New("camera cannot be nil")
	}

	if err := c.position.Validate(); err != nil {
		return errors.New("camera " + err.Error())
	}

	if math.IsNaN(c.focus) || math.IsInf(c.focus, 0) || c.focus <= 0 {
		return errors.New("camera focus must be finite and > 0")
	}

	if math.IsNaN(c.vfov) || c.vfov <= 0 || c.vfov >= 180 {
		return errors.New("camera vfov must be in (0, 180)")
	}

	return nil
}
