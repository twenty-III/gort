package material

import (
	"github.com/twenty-III/gort/internal/color"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/world"
)

type Lambertian struct {
	Attenuation color.Color
}

func NewLambertian(attenuation color.Color) *Lambertian {
	return &Lambertian{attenuation}
}

func (l *Lambertian) Scatter(rayIn geom.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	randomUnitVec := geom.RandomUnitVec3()
	newDir := hit.Normal.Add(randomUnitVec)
	if newDir.IsNearZero() {
		newDir = hit.Normal
	}

	return world.ScatterRecord{
		ScatteredRay: geom.NewRay(hit.Point, newDir),
		Attenuation:  l.Attenuation,
	}, true
}
