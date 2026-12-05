package object

import (
	"errors"
	"fmt"
	"math"

	"github.com/twenty-III/gort/geom"
)

type Sphere struct {
	Radius float64
	Center geom.Point3
}

func NewSphere(radius float64, center geom.Point3) *Sphere {
	return &Sphere{radius, center}
}

func (s *Sphere) Validate() error {
	if s == nil {
		return errors.New("sphere cannot be nil")
	}

	if s.Radius <= 0 || math.IsNaN(s.Radius) || math.IsInf(s.Radius, 1) {
		return errors.New("sphere radius must be finite and > 0")
	}

	if err := s.Center.Validate(); err != nil {
		return fmt.Errorf("sphere center: %w", err)
	}

	return nil
}

func (s *Sphere) Hit(ray geom.Ray, rayInterval geom.Interval) (HitRecord, bool) {
	oc := s.Center.Sub(ray.Origin)

	a := ray.Direction.LenSq()
	h := ray.Direction.Dot(oc)
	c := oc.LenSq() - s.Radius*s.Radius

	des := h*h - a*c
	if des < 0 {
		return HitRecord{}, false
	}

	sqrtD := math.Sqrt(des)
	root1 := (h - sqrtD) / a
	root2 := (h + sqrtD) / a

	if rayInterval.Surrounds(root1) {
		return HitRecord{
			T:      root1,
			Normal: ray.At(root1).Sub(s.Center).Scale(1 / s.Radius),
		}, true
	}

	if rayInterval.Surrounds(root2) {
		return HitRecord{
			T:      root2,
			Normal: ray.At(root2).Sub(s.Center).Scale(1 / s.Radius),
		}, true
	}

	return HitRecord{}, false
}
