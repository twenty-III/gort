package object

import (
	"raytrac/internal/shared/geom"
)

type HitRecord struct {
	Pt     geom.Point3
	Normal geom.Vec3
	T      float64
}

type Hitable interface {
	Hit(ry geom.Ray, tmin, tmax float64) (HitRecord, bool)
}
