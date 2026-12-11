package material

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
	"github.com/twenty-III/gort/world"
)

type Metal struct {
	Fuzz   float64
	Albedo color.Color
}

func NewMetal(fuzz float64, albedo color.Color) *Metal {
	return &Metal{fuzz, albedo}
}

func (m *Metal) Scatter(rayIn ray.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	scattered := rayIn.Reflect(hit.Point, hit.Normal).Nudge(geom.RandomUnitVec3().Scale(m.Fuzz))

	return world.ScatterRecord{
		ScatteredRay: scattered,
		Attenuation:  m.Albedo,
	}, hit.Normal.Dot(scattered.Direction()) > 0
}
