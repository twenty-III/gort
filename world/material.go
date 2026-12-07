package world

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
)

type ScatterRecord struct {
	ScatteredRay geom.Ray
	Attenuation  color.Color
}

type Material interface {
	Scatter(rayIn geom.Ray, hit Hit) (ScatterRecord, bool)
	Validate() error
}
