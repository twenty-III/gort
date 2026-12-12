package background

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
)

func Solid(c rgb.Color) world.BackgroundFunc {
	return func(geom.Ray) rgb.Color {
		return c
	}
}

func Gradient(top, bottom rgb.Color) world.BackgroundFunc {
	return func(r geom.Ray) rgb.Color {
		unitDir := r.Dir.Unit()
		t := geom.Clamp01(0.5 * (unitDir.Y + 1))
		return bottom.Lerp(top, t)
	}
}
