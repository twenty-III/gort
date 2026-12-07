package materials

import (
	"errors"
	"fmt"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world"
)

type Lambertian struct {
	Attenuation color.Color
}

func NewLambertian(attenuation color.Color) *Lambertian {
	return &Lambertian{attenuation}
}

func (l *Lambertian) Scatter(rayIn geom.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	return world.ScatterRecord{
		ScatteredRay: geom.NewRay(hit.Point, geom.RandomHemiUnitVec3(hit.Normal)),
		Attenuation:  l.Attenuation,
	}, true
}

func (l *Lambertian) Validate() error {
	if err := l.Attenuation.Validate(); err != nil {
		return fmt.Errorf("lambertian attenuation: %w", err)
	}

	if l.Attenuation.R > 1 || l.Attenuation.G > 1 || l.Attenuation.B > 1 {
		return errors.New("lambertian attenuation channels must be <= 1")
	}

	return nil
}
