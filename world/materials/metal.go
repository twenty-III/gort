package materials

import (
	"errors"
	"fmt"
	"math"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world"
)

type Metal struct {
	Fuzz   float64
	Albedo color.Color
}

func NewMetal(fuzz float64, albedo color.Color) *Metal {
	return &Metal{fuzz, albedo}
}

func (m *Metal) Scatter(rayIn geom.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	reflected := rayIn.Direction.Reflect(hit.Normal)
	fuzzedDir := reflected.Norm().Add(geom.RandomUnitVec3().Scale(m.Fuzz))
	scattered := geom.NewRay(hit.Point, fuzzedDir)

	return world.ScatterRecord{
		ScatteredRay: scattered,
		Attenuation:  m.Albedo,
	}, hit.Normal.Dot(scattered.Direction) > 0
}

func (m *Metal) Validate() error {
	if err := m.Albedo.Validate(); err != nil {
		return fmt.Errorf("metal albedo: %w", err)
	}

	if m.Albedo.R > 1 || m.Albedo.G > 1 || m.Albedo.B > 1 {
		return errors.New("metal albedo channels must be <= 1")
	}

	if math.IsNaN(m.Fuzz) || m.Fuzz < 0 || m.Fuzz > 1 {
		return errors.New("metal fuzz must be in [0, 1]")
	}

	return nil
}
