package object

import (
	"raytrac/internal/shared/geom"
)

type HitRecord struct {
	T      float64
	Normal geom.Vec3
}

type Hitable interface {
	Hit(ry geom.Ray, rayT geom.Interval) (HitRecord, bool)
}
