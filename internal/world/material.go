package world

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
)

type ScatterRecord struct {
	ScatteredRay geom.Ray
	Attenuation  rgb.Color
}

type Material interface {
	Scatter(rayIn geom.Ray, hit Hit) (ScatterRecord, bool)
}
