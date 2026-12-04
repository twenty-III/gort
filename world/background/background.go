package background

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
)

type BackgroundFunc func(ray geom.Ray) color.Color

func Solid(c color.Color) BackgroundFunc {
	return func(geom.Ray) color.Color {
		return c
	}
}

func Gradient(bottom, top color.Color) BackgroundFunc {
	return func(ray geom.Ray) color.Color {
		t := geom.Clamp01(0.5 * (ray.Direction.Norm().Y + 1))
		return bottom.Lerp(top, t)
	}
}
