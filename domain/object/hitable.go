package object

import "github.com/twenty-III/gort/domain/geom"

type HitRecord struct {
	T      float64
	Normal geom.Vec3
}

type Hitable interface {
	Hit(ry geom.Ray, rayIv geom.Interval) (HitRecord, bool)
}
