package object

import (
	"math"

	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/scene"
)

type Sphere struct {
	Radius float64
	Center geom.Point3
}

func NewSphere(radius float64, center geom.Point3) Sphere {
	return Sphere{radius, center}
}

func (s Sphere) Hit(ray geom.Ray, rayIv geom.Interval) (scene.HitRecord, bool) {
	oc := s.Center.Sub(ray.Origin)

	a := ray.Direction.LenSq()
	h := ray.Direction.Dot(oc)
	c := oc.LenSq() - s.Radius*s.Radius

	des := h*h - a*c
	if des < 0 {
		return scene.HitRecord{}, false
	}

	sqrtD := math.Sqrt(des)
	root1 := (h - sqrtD) / a
	root2 := (h + sqrtD) / a

	if rayIv.Surrounds(root1) {
		return scene.HitRecord{
			T:      root1,
			Normal: ray.At(root1).Sub(s.Center).Scale(1 / s.Radius),
		}, true
	}

	if rayIv.Surrounds(root2) {
		return scene.HitRecord{
			T:      root2,
			Normal: ray.At(root2).Sub(s.Center).Scale(1 / s.Radius),
		}, true
	}

	return scene.HitRecord{}, false
}
