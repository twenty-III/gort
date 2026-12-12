package camera

import (
	"math"

	"github.com/twenty-III/gort/internal/geom"
)

type Camera struct {
	lookFrom geom.Point3
	lookAt   geom.Point3
	vUp      geom.Vec3

	vFov float64
}

func New(lookFrom, lookAt geom.Point3, opts ...Option) *Camera {
	c := &Camera{
		lookFrom: lookFrom,
		lookAt:   lookAt,
		vUp:      geom.V3(0, 1, 0),
		vFov:     90,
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
	focus := c.lookFrom.Sub(c.lookAt).Len()

	// camera basis vectors
	zn := c.lookFrom.Sub(c.lookAt).Unit()
	xn := c.vUp.Cross(zn).Unit()
	yn := zn.Cross(xn)

	viewportHeight := 2 * math.Tan(geom.DegToRad(c.vFov)/2) * focus
	viewportWidth := viewportHeight * (float64(width) / float64(height))

	viewPortX := xn.Scale(viewportWidth)
	viewPortY := yn.Scale(-viewportHeight)

	pixelDx := viewPortX.Scale(1.0 / float64(width))
	pixelDy := viewPortY.Scale(1.0 / float64(height))

	upperLeft := c.lookAt.Move(
		viewPortX.Scale(-0.5).Add(viewPortY.Scale(-0.5)),
	)
	pixel00 := upperLeft.Move(
		pixelDx.Add(pixelDy).Scale(0.5),
	)

	return &View{
		origin:  c.lookFrom,
		pixel00: pixel00,
		pixelDx: pixelDx,
		pixelDy: pixelDy,
	}
}
