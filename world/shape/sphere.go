package shape

import (
	"math"

	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
	"github.com/twenty-III/gort/world"
)

type Sphere struct {
	Center geom.Point3
	Radius float64
}

func NewSphere(center geom.Point3, radius float64) *Sphere {
	return &Sphere{
		Center: center,
		Radius: radius,
	}
}

func (s *Sphere) Hit(r ray.Ray, rayInterval geom.Interval) (world.Hit, bool) {
	oc := s.Center.Sub(r.Origin())

	a := r.Direction().LenSq()
	h := r.Direction().Dot(oc)
	c := oc.LenSq() - s.Radius*s.Radius

	des := h*h - a*c
	if des < 0 {
		return world.Hit{}, false
	}

	sqrtD := math.Sqrt(des)
	root1 := (h - sqrtD) / a
	root2 := (h + sqrtD) / a

	if rayInterval.Surrounds(root1) {
		return s.hitResults(root1, r), true
	}

	if rayInterval.Surrounds(root2) {
		return s.hitResults(root2, r), true
	}

	return world.Hit{}, false
}

func (s *Sphere) hitResults(t float64, r ray.Ray) world.Hit {
	pt := r.At(t)
	normal := pt.Sub(s.Center).Scale(1 / s.Radius)
	frontFace := r.Direction().Dot(normal) < 0
	if !frontFace {
		normal = normal.Neg()
	}

	return world.Hit{
		T:         t,
		Point:     pt,
		Normal:    normal,
		FrontFace: frontFace,
	}
}
