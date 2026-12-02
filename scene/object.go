package scene

import "github.com/twenty-III/gort/geom"

type HitRecord struct {
	T      float64
	Normal geom.Vec3
}

type Object interface {
	Hit(ray geom.Ray, rayIv geom.Interval) (HitRecord, bool)
}
