package geom

import (
	"math"
)

type Vec3 struct {
	X, Y, Z float64
}

func NewVec3(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (v Vec3) Add(u Vec3) Vec3 {
	return NewVec3(v.X+u.X, v.Y+u.Y, v.Z+u.Z)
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

func (v Vec3) Neg() Vec3 {
	return v.Scale(-1)
}

func (v Vec3) Sub(u Vec3) Vec3 {
	return v.Add(u.Neg())
}

func (v Vec3) LenSq() float64 {
	return v.Dot(v)
}

func (v Vec3) Len() float64 {
	return math.Sqrt(v.LenSq())
}

func (v Vec3) Norm() Vec3 {
	return v.Scale(1 / v.Len())
}

func (v Vec3) IsNearZeroEps(eps float64) bool {
	return IsNearZeroEps(v.X, eps) &&
		IsNearZeroEps(v.Y, eps) &&
		IsNearZeroEps(v.Z, eps)
}

func (v Vec3) IsNearZero() bool {
	return v.IsNearZeroEps(Eps)
}

func RandomVec3() Vec3 {
	return NewVec3(
		RandFloat64(),
		RandFloat64(),
		RandFloat64(),
	)
}

func RandomVec3Range(min, max float64) Vec3 {
	return NewVec3(
		RandFloat64Range(min, max),
		RandFloat64Range(min, max),
		RandFloat64Range(min, max),
	)
}

func RandomUnitVec3() Vec3 {
	for {
		v := RandomVec3Range(-1, 1)
		lenSq := v.LenSq()
		if 1e-160 < lenSq && lenSq <= 1 {
			return v.Scale(1 / math.Sqrt(lenSq))
		}
	}
}
