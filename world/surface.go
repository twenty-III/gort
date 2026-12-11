package world

import (
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
)

type Hit struct {
	T         float64
	Point     geom.Point3
	Normal    geom.Vec3
	FrontFace bool
}

type Surface struct {
	Hit
	mat Material
}

func (s Surface) Scatter(rayIn ray.Ray) (ScatterRecord, bool) {
	if s.mat == nil {
		return ScatterRecord{}, false
	}

	return s.mat.Scatter(rayIn, s.Hit)
}
