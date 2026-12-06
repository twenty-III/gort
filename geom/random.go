package geom

import (
	"math/rand/v2"
)

func RandomVec3() Vec3 {
	return NewVec3(rand.Float64(), rand.Float64(), rand.Float64())
}

func RandomRangeVec3(min, max float64) Vec3 {
	return NewVec3(randRange(min, max), randRange(min, max), randRange(min, max))
}

func RandomUnitVec3() Vec3 {
	for {
		v := NewVec3(randRange(-1, 1), randRange(-1, 1), randRange(-1, 1))
		if !v.IsNear0() || v.LenSq() <= 1 {
			return v
		}
	}
}

func RandomHemiUnitVec3(normal Vec3) Vec3 {
	for {
		dir := normal.Add(RandomUnitVec3())
		if !dir.IsNear0() {
			return dir
		}
	}
}

func randRange(min, max float64) float64 {
	return min + (max-min)*rand.Float64()
}
