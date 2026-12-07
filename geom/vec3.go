package geom

import (
	"math"
	"math/rand/v2"
)

type Vec3 struct {
	X, Y, Z float64
}

func NewVec3(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (v Vec3) Validate() error {
	return validateFinite3("vec3", v.X, v.Y, v.Z)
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

func (v Vec3) Reflect(normal Vec3) Vec3 {
	return v.Sub(normal.Scale(2 * normal.Dot(v)))
}

func (v Vec3) IsNear0() bool {
	const nearZeroEps = 1e-8
	return math.Abs(v.X) < nearZeroEps &&
		math.Abs(v.Y) < nearZeroEps &&
		math.Abs(v.Z) < nearZeroEps
}

func RandomVec3() Vec3 {
	return NewVec3(rand.Float64(), rand.Float64(), rand.Float64())
}

func RandomRangeVec3(min, max float64) Vec3 {
	return RandomVec3().Scale(max - min).Add(NewVec3(min, min, min))
}

func RandomUnitVec3() Vec3 {
	for {
		v := RandomRangeVec3(-1, 1)
		lenSq := v.LenSq()
		if 1e-160 < lenSq && lenSq <= 1 {
			return v.Scale(1 / math.Sqrt(lenSq))
		}
	}
}

func RandomHemiUnitVec3(normal Vec3) Vec3 {
	dir := normal.Add(RandomUnitVec3())
	if dir.IsNear0() {
		return normal
	}
	return dir
}
