package material

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world"
)

const (
	MediumAir   = 1.0
	MediumWater = 1.33
)

type Dielectric struct {
	RefrectiveIdx float64
}

func NewDielectric(refrectiveIdx float64) *Dielectric {
	return &Dielectric{refrectiveIdx}
}

func (d *Dielectric) Scatter(rayIn geom.Ray, hit world.Hit) (world.ScatterRecord, bool) {
	riIn := MediumWater
	riOut := d.RefrectiveIdx

	if !hit.FrontFace {
		riIn, riOut = riOut, riIn
	}

	return world.ScatterRecord{
		ScatteredRay: rayIn.Refrect(hit.Point, hit.Normal, riIn, riOut),
		Attenuation:  color.White,
	}, true
}
