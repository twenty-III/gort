package geom

import (
	"math"
)

type Ray struct {
	O   Point3
	Dir Vec3
}

func Ry(origin Point3, dir Vec3) Ray {
	return Ray{origin, dir}
}

func (r Ray) At(t float64) Point3 {
	return r.O.Move(r.Dir.Scale(t))
}

func (r Ray) Nudge(delta Vec3) Ray {
	return Ry(r.O, r.Dir.Add(delta))
}

func (r Ray) Reflect(pt Point3, normal Vec3) Ray {
	dir := r.Dir
	newDir := dir.Sub(normal.Scale(2 * normal.Dot(dir)))
	return Ry(pt, newDir)
}

func (r Ray) Refrect(pt Point3, normal Vec3, eta float64) Ray {
	unitDir := r.Dir.Unit()
	cosThetaIn := min(-unitDir.Dot(normal), 1.0)

	sinThetaIn := math.Sqrt(1 - cosThetaIn*cosThetaIn)
	if eta*sinThetaIn >= 1 || reflectance(cosThetaIn, eta) > RandFloat64() {
		return r.Reflect(pt, normal)
	}

	rPrp := unitDir.Add(normal.Scale(cosThetaIn)).Scale(eta)
	rPll := normal.Scale(-math.Sqrt(max(0, 1-rPrp.LenSq())))
	return Ry(pt, rPrp.Add(rPll))
}

func reflectance(cosThetaIn, eta float64) float64 {
	r0 := math.Pow((1-eta)/(1+eta), 2)
	return r0 + (1-r0)*math.Pow(1-cosThetaIn, 5)
}
