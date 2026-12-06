package geom

import (
	"errors"
	"math"
)

type Vec3 struct {
	X, Y, Z float64
}

func NewVec3(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (v Vec3) Validate() error {
	for _, c := range [3]float64{v.X, v.Y, v.Z} {
		if math.IsNaN(c) || math.IsInf(c, 0) {
			return errors.New("vec3 coordinates must be finite")
		}
	}
	return nil
}

func (v Vec3) Len() float64 {
	return math.Sqrt(v.LenSq())
}

func (v Vec3) LenSq() float64 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z
}

func (v Vec3) Neg() Vec3 {
	return NewVec3(-v.X, -v.Y, -v.Z)
}

func (v Vec3) Norm() Vec3 {
	l := v.Len()
	if l == 0 {
		return Vec3{}
	}
	return v.Scale(1 / l)
}

func (v Vec3) Add(u Vec3) Vec3 {
	return NewVec3(v.X+u.X, v.Y+u.Y, v.Z+u.Z)
}

func (v Vec3) Sub(u Vec3) Vec3 {
	return NewVec3(v.X-u.X, v.Y-u.Y, v.Z-u.Z)
}

func (v Vec3) Scale(f float64) Vec3 {
	return NewVec3(f*v.X, f*v.Y, f*v.Z)
}

func (v Vec3) Dot(u Vec3) float64 {
	return v.X*u.X + v.Y*u.Y + v.Z*u.Z
}

func (v Vec3) Cross(u Vec3) Vec3 {
	return NewVec3(
		v.Y*u.Z-v.Z*u.Y,
		v.Z*u.X-v.X*u.Z,
		v.X*u.Y-v.Y*u.X,
	)
}

func (v Vec3) IsNear0() bool {
	lim := 1e-8
	return v.X <= lim && v.Y <= lim && v.Z <= lim
}
