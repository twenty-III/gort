package object

import (
	"github.com/twenty-III/gort/geom"
)

type HitRecord struct {
	T      float64
	Normal geom.Vec3
}

type Hitable interface {
	Hit(ray geom.Ray, rayInterval geom.Interval) (HitRecord, bool)
	Validate() error
}
