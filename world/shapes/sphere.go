package shapes

import (
	"errors"
	"fmt"
	"math"

	"github.com/twenty-III/gort/geom"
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

func (s *Sphere) Hit(ray geom.Ray, rayInterval geom.Interval) (world.Hit, bool) {
	oc := s.Center.Sub(ray.Origin)

	a := ray.Direction.LenSq()
	h := ray.Direction.Dot(oc)
	c := oc.LenSq() - s.Radius*s.Radius

	des := h*h - a*c
	if des < 0 {
		return world.Hit{}, false
	}

	sqrtD := math.Sqrt(des)
	root1 := (h - sqrtD) / a
	root2 := (h + sqrtD) / a

	if rayInterval.Surrounds(root1) {
		return world.Hit{
			T:      root1,
			Point:  ray.At(root1),
			Normal: ray.At(root1).Sub(s.Center).Scale(1 / s.Radius),
		}, true
	}

	if rayInterval.Surrounds(root2) {
		return world.Hit{
			T:      root2,
			Point:  ray.At(root2),
			Normal: ray.At(root2).Sub(s.Center).Scale(1 / s.Radius),
		}, true
	}

	return world.Hit{}, false
}

func (s *Sphere) Validate() error {
	if err := s.Center.Validate(); err != nil {
		return fmt.Errorf("sphere center: %w", err)
	}

	if s.Radius <= 0 || math.IsNaN(s.Radius) || math.IsInf(s.Radius, 0) {
		return errors.New("sphere radius must be finite and > 0")
	}

	return nil
}
