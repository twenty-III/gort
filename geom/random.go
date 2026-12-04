package geom

import (
	"math"
	"math/rand/v2"
)

func RandomVec3() Vec3 {
	return NewVec3(rand.Float64(), rand.Float64(), rand.Float64())
}

func RandomRangeVec3(min, max float64) Vec3 {
	return NewVec3(randRange(min, max), randRange(min, max), randRange(min, max))
}

func RandomUnitVec3() Vec3 {
	z := randRange(-1, 1)
	phi := randRange(0, 2*math.Pi)
	x := math.Sqrt(1 - z*z)
	return NewVec3(x*math.Cos(phi), x*math.Sin(phi), z)
}

func RandomHemiUnitVec3(normal Vec3) Vec3 {
	v := RandomUnitVec3()
	if v.Dot(normal) > 0 {
		return v
	}
	return v.Neg()
}

func randRange(min, max float64) float64 {
	return min + (max-min)*rand.Float64()
}
