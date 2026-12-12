package geom

import (
	"math"
	"math/rand/v2"
)

const Eps = 1e-8

func DegToRad(degree float64) float64 {
	return degree * math.Pi / 180
}

func Clamp01(v float64) float64 {
	return max(0, min(1, v))
}

func IsNearZeroEps(val, eps float64) bool {
	return math.Abs(val) < eps
}

func IsNearZero(val float64) bool {
	return IsNearZeroEps(val, Eps)
}

func RandFloat64() float64 {
	return rand.Float64()
}

func RandFloat64Range(min, max float64) float64 {
	return RandFloat64()*(max-min) + min
}
