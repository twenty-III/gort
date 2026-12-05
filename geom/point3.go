package geom

import (
	"errors"
	"math"
)

type Point3 struct {
	X, Y, Z float64
}

func NewPoint3(x, y, z float64) Point3 {
	return Point3{X: x, Y: y, Z: z}
}

func (p Point3) Validate() error {
	for _, c := range [3]float64{p.X, p.Y, p.Z} {
		if math.IsNaN(c) || math.IsInf(c, 0) {
			return errors.New("point3 coordinates must be finite")
		}
	}
	return nil
}

func (p Point3) Move(offset Vec3) Point3 {
	return NewPoint3(p.X+offset.X, p.Y+offset.Y, p.Z+offset.Z)
}

func (p Point3) Sub(q Point3) Vec3 {
	return NewVec3(p.X-q.X, p.Y-q.Y, p.Z-q.Z)
}
