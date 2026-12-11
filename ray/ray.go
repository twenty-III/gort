package ray

import (
	"math"
	"math/rand/v2"

	"github.com/twenty-III/gort/geom"
)

type Ray struct {
	origin    geom.Point3
	direction geom.Vec3
}

func New(origin geom.Point3, direction geom.Vec3) Ray {
	return Ray{origin, direction.Norm()}
}

func (r Ray) Origin() geom.Point3 {
	return r.origin
}

func (r Ray) Direction() geom.Vec3 {
	return r.direction
}

func (r Ray) At(t float64) geom.Point3 {
	return r.origin.Move(r.direction.Scale(t))
}

func (r Ray) Nudge(delta geom.Vec3) Ray {
	return New(r.origin, r.direction.Add(delta))
}

func (r Ray) Reflect(pt geom.Point3, normal geom.Vec3) Ray {
	dir := r.direction
	newDir := dir.Sub(normal.Scale(2 * normal.Dot(dir)))
	return New(pt, newDir)
}

func (r Ray) Refrect(pt geom.Point3, normal geom.Vec3, riIn, riOut float64) Ray {
	cosThetaIn := min(-r.direction.Dot(normal), 1.0)
	inOverOut := riIn / riOut

	sinThetaIn := math.Sqrt(1 - cosThetaIn*cosThetaIn)
	if inOverOut*sinThetaIn >= 1 || reflectance(cosThetaIn, inOverOut) > rand.Float64() {
		return r.Reflect(pt, normal)
	}

	rPrp := r.direction.Add(normal.Scale(cosThetaIn)).Scale(inOverOut)
	rPll := normal.Scale(-math.Sqrt(1 - rPrp.LenSq()))
	return New(pt, rPrp.Add(rPll))
}

func reflectance(cosThetaIn, refrectiveIdx float64) float64 {
	r0 := math.Pow((1-refrectiveIdx)/(1+refrectiveIdx), 2)
	return r0 + (1-r0)*math.Pow(1-cosThetaIn, 5)
}
