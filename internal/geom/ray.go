package geom

import (
	"math"
)

type Ray struct {
	O   Point3
	Dir Vec3
}

func NewRay(origin Point3, dir Vec3) Ray {
	return Ray{origin, dir}
}

func (r Ray) At(t float64) Point3 {
	return r.O.Move(r.Dir.Scale(t))
}

func (r Ray) Nudge(delta Vec3) Ray {
	return NewRay(r.O, r.Dir.Add(delta))
}

func (r Ray) Reflect(pt Point3, normal Vec3) Ray {
	dir := r.Dir
	newDir := dir.Sub(normal.Scale(2 * normal.Dot(dir)))
	return NewRay(pt, newDir)
}

func (r Ray) Refrect(pt Point3, normal Vec3, riIn, riOut float64) Ray {
	cosThetaIn := min(-r.Dir.Dot(normal), 1.0)
	inOverOut := riIn / riOut

	sinThetaIn := math.Sqrt(1 - cosThetaIn*cosThetaIn)
	if inOverOut*sinThetaIn >= 1 || reflectance(cosThetaIn, inOverOut) > RandFloat64() {
		return r.Reflect(pt, normal)
	}

	rPrp := r.Dir.Add(normal.Scale(cosThetaIn)).Scale(inOverOut)
	rPll := normal.Scale(-math.Sqrt(1 - rPrp.LenSq()))
	return NewRay(pt, rPrp.Add(rPll))
}

func reflectance(cosThetaIn, refrectiveIdx float64) float64 {
	r0 := math.Pow((1-refrectiveIdx)/(1+refrectiveIdx), 2)
	return r0 + (1-r0)*math.Pow(1-cosThetaIn, 5)
}
