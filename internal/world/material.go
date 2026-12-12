package world

import (
	"github.com/twenty-III/gort/internal/color"
	"github.com/twenty-III/gort/internal/geom"
)

type ScatterRecord struct {
	ScatteredRay geom.Ray
	Attenuation  color.Color
}

type Material interface {
	Scatter(rayIn geom.Ray, hit Hit) (ScatterRecord, bool)
}
