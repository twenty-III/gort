package camera

import (
	"math"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/object"
)

type Camera struct {
	Position geom.Point3
	Focus    float64
	VFov     float64
}

func New() Camera {
	return Camera{
		Position: geom.NewPoint3(0, 0, 0),
		Focus:    1,
		VFov:     90,
	}
}

func (c Camera) Capture(world object.Hitable, width, height int) *Image {
	if width <= 0 || height <= 0 {
		return NewImage(0, 0)
	}

	img := NewImage(width, height)
	vp := c.viewport(width, height)

	for y := range height {
		for x := range width {
			ray := vp.ray(c.Position, x, y)
			img.Set(x, y, rayColor(ray, world))
		}
	}

	return img
}

type viewport struct {
	pixel00 geom.Point3
	pixelDx geom.Vec3
	pixelDy geom.Vec3
}

func (c Camera) viewport(width, height int) viewport {
	viewportHeight := 2 * math.Tan(geom.DegToRad(c.VFov)/2)
	viewportWidth := viewportHeight * (float64(width) / float64(height))

	viewPortX := geom.NewVec3(viewportWidth, 0, 0)
	viewPortY := geom.NewVec3(0, -viewportHeight, 0)

	pixelDx := viewPortX.Scale(1.0 / float64(width))
	pixelDy := viewPortY.Scale(1.0 / float64(height))

	upperLeft := c.Position.Move(geom.Sum(
		geom.NewVec3(0, 0, -c.Focus),
		viewPortX.Scale(-0.5),
		viewPortY.Scale(-0.5),
	))
	pixel00 := upperLeft.Move(
		geom.Sum(pixelDx, pixelDy).Scale(0.5),
	)

	return viewport{
		pixel00: pixel00,
		pixelDx: pixelDx,
		pixelDy: pixelDy,
	}
}

func (vp viewport) ray(origin geom.Point3, x, y int) geom.Ray {
	loc := vp.pixel00.Move(
		vp.pixelDx.Scale(float64(x)).Add(vp.pixelDy.Scale(float64(y))),
	)
	return geom.NewRay(origin, loc.Sub(origin))
}

func rayColor(ray geom.Ray, world object.Hitable) color.Color {
	hr, ok := world.Hit(ray, geom.NewInterval(0.001, math.Inf(1)))
	if ok {
		return color.RGB(hr.Normal.X+1, hr.Normal.Y+1, hr.Normal.Z+1).Scale(0.5)
	}
	return color.Olive
}
