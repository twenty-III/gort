package geom

import "github.com/twenty-III/gort/random"

func RandomVec3() Vec3 {
	return NewVec3(random.Float64(), random.Float64(), random.Float64())
}

func RandomRangeVec3(min, max float64) Vec3 {
	return NewVec3(random.RangeFloat64(min, max), random.RangeFloat64(min, max), random.RangeFloat64(min, max))
}

func RandomUnitVec3() Vec3 {
	for {
		v := RandomRangeVec3(-1, 1)
		if 0 < v.LenSq() && v.LenSq() <= 1 {
			return v.Norm()
		}
	}
}

func RandomHemiUnitVec3(normal Vec3) Vec3 {
	v := RandomUnitVec3()
	if v.Dot(normal) > 0 {
		return v
	}
	return v.Neg()
}
