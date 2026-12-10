package camera

import (
	"math"

	"github.com/twenty-III/gort/geom"
)

type Camera struct {
	position geom.Point3
	focus    float64
	vfov     float64
}

func New(opts ...Option) *Camera {
	c := &Camera{
		position: geom.NewPoint3(0, 0, 0),
		focus:    1,
		vfov:     90,
	}

	c.Update(opts...)

	return c
}

func (c *Camera) Update(opts ...Option) {
	for _, opt := range opts {
		opt(c)
	}
}

func (c *Camera) View(width, height int) *View {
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

	return &View{
		origin:  c.position,
		pixel00: pixel00,
		pixelDx: pixelDx,
		pixelDy: pixelDy,
	}
}
