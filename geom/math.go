package geom

import (
	"errors"
	"math"
)

func DegToRad(degree float64) float64 {
	return degree * math.Pi / 180
}

func Clamp01(v float64) float64 {
	return max(0, min(1, v))
}

func SmoothStep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := Clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validateFinite3(kind string, x, y, z float64) error {
	if !isFinite(x) || !isFinite(y) || !isFinite(z) {
		return errors.New(kind + " coordinates must be finite")
	}
	return nil
}
