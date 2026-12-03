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
	Strat    int
}

func New() Camera {
	return Camera{
		Position: geom.NewPoint3(0, 0, 0),
		Focus:    1,
		VFov:     90,
		Strat:    5,
	}
}

func (c Camera) Capture(world object.Hitable, width, height int) *Image {
	if width <= 0 || height <= 0 {
		return NewImage(0, 0)
	}

	img := NewImage(width, height)
	vp := c.viewport(width, height)
	invStrat := 1 / float64(c.Strat)

	for y := range height {
		for x := range width {
			pixClr := color.White
			for sy := range c.Strat {
				for sx := range c.Strat {
					ox := float64(x) - 0.5 + float64(sx)*invStrat
					oy := float64(y) - 0.5 + float64(sy)*invStrat

					ray := vp.ray(c.Position, ox, oy)
					pixClr = pixClr.Add(rayColor(ray, world))
				}
			}
			img.Set(x, y, pixClr.Scale(invStrat*invStrat))
		}
	}

	return img
}

func (c Camera) viewport(width, height int) viewport {
	viewportHeight := 2 * math.Tan(geom.DegToRad(c.VFov)/2)
	viewportWidth := viewportHeight * (float64(width) / float64(height))

	viewPortX := geom.NewVec3(viewportWidth, 0, 0)
	viewPortY := geom.NewVec3(0, -viewportHeight, 0)

	pixelDx := viewPortX.Scale(1.0 / float64(width))
	pixelDy := viewPortY.Scale(1.0 / float64(height))

	upperLeft := c.Position.Move(
		geom.NewVec3(0, 0, -c.Focus).
			Add(viewPortX.Scale(-0.5)).
			Add(viewPortY.Scale(-0.5)),
	)
	pixel00 := upperLeft.Move(
		pixelDx.Add(pixelDy).Scale(0.5),
	)

	return viewport{
		pixel00: pixel00,
		pixelDx: pixelDx,
		pixelDy: pixelDy,
	}
}

func rayColor(ray geom.Ray, world object.Hitable) color.Color {
	hr, ok := world.Hit(ray, geom.NewInterval(0.001, math.Inf(1)))
	if ok {
		return color.RGB(hr.Normal.X+1, hr.Normal.Y+1, hr.Normal.Z+1).Scale(0.5)
	}
	return color.Black
}
