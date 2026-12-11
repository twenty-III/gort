package material

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
	"github.com/twenty-III/gort/world"
)

type Lambertian struct {
	Attenuation color.Color
}

func NewLambertian(attenuation color.Color) *Lambertian {
	return &Lambertian{attenuation}
}

func (l *Lambertian) Scatter(rayIn ray.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	return world.ScatterRecord{
		ScatteredRay: ray.New(hit.Point, geom.RandomHemiUnitVec3(hit.Normal)),
		Attenuation:  l.Attenuation,
	}, true
}
