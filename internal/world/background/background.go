package background

import (
	"github.com/twenty-III/gort/internal/color"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/world"
)

func Solid(c color.Color) world.BackgroundFunc {
	return func(geom.Ray) color.Color {
		return c
	}
}

func Gradient(top, bottom color.Color) world.BackgroundFunc {
	return func(r geom.Ray) color.Color {
		t := geom.Clamp01(0.5 * (r.Direction().Y + 1))
		return bottom.Lerp(top, t)
	}
}
