package materials

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world"
)

type Metal struct {
	Albedo color.Color
}

func NewMetal(albedo color.Color) *Metal {
	return &Metal{albedo}
}

func (m *Metal) Scatter(rayIn geom.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	reflected := rayIn.Direction.Reflect(hit.Normal)
	scattered := geom.NewRay(hit.Point, reflected)
	return world.ScatterRecord{
		ScatteredRay: scattered,
		Attenuation:  m.Albedo,
	}, true
}
