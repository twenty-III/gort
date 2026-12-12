package material

import (
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/rgb"
	"github.com/twenty-III/gort/internal/world"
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
	eta := d.RefrectiveIdx
	if hit.FrontFace {
		eta = 1 / d.RefrectiveIdx
	}

	return world.ScatterRecord{
		ScatteredRay: rayIn.Refrect(hit.Point, hit.Normal, eta),
		Attenuation:  rgb.White,
	}, true
}
