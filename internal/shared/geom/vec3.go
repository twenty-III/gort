package geom

import (
	"math"
)

type Vec3 struct {
	X, Y, Z float64
}

func Vec(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func Sum(vecs ...Vec3) Vec3 {
	var res Vec3
	for _, v := range vecs {
		res = res.Add(v)
	}
	return res
}

func (v Vec3) Len() float64 {
	return math.Sqrt(v.LenSq())
}

func (v Vec3) LenSq() float64 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z
}

func (v Vec3) Neg() Vec3 {
	return Vec(-v.X, -v.Y, -v.Z)
}

func (v Vec3) Norm() Vec3 {
	l := v.Len()
	if l == 0 {
		return Vec3{}
	}
	return v.Scale(1 / l)
}

func (v Vec3) Add(u Vec3) Vec3 {
	return Vec(v.X+u.X, v.Y+u.Y, v.Z+u.Z)
}

func (v Vec3) Sub(u Vec3) Vec3 {
	return Vec(v.X-u.X, v.Y-u.Y, v.Z-u.Z)
}

func (v Vec3) Scale(f float64) Vec3 {
	return Vec(f*v.X, f*v.Y, f*v.Z)
}

func (v Vec3) Lerp(to Vec3, t float64) Vec3 {
	return v.Scale(1 - t).Add(to.Scale(t))
}

func (v Vec3) Dot(u Vec3) float64 {
	return v.X*u.X + v.Y*u.Y + v.Z*u.Z
}

func (v Vec3) Cross(u Vec3) Vec3 {
	return Vec(
		v.Y*u.Z-v.Z*u.Y,
		v.Z*u.X-v.X*u.Z,
		v.X*u.Y-v.Y*u.X,
	)
}
