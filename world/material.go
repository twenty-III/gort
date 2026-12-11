package world

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/ray"
)

type ScatterRecord struct {
	ScatteredRay ray.Ray
	Attenuation  color.Color
}

type Material interface {
	Scatter(rayIn ray.Ray, hit Hit) (ScatterRecord, bool)
}
