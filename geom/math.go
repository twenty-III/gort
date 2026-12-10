package geom

import (
	"math"
)

func DegToRad(degree float64) float64 {
	return degree * math.Pi / 180
}

func Clamp01(v float64) float64 {
	return max(0, min(1, v))
}
