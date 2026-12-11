package background

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
	"github.com/twenty-III/gort/world"
)

func Solid(c color.Color) world.BackgroundFunc {
	return func(ray.Ray) color.Color {
		return c
	}
}

func Gradient(top, bottom color.Color) world.BackgroundFunc {
	return func(r ray.Ray) color.Color {
		t := geom.Clamp01(0.5 * (r.Direction().Y + 1))
		return bottom.Lerp(top, t)
	}
}
