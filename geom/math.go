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

// IsFinite reports whether v is neither NaN nor infinite.
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validateFinite3(kind string, x, y, z float64) error {
	if !IsFinite(x) || !IsFinite(y) || !IsFinite(z) {
		return errors.New(kind + " coordinates must be finite")
	}
	return nil
}
