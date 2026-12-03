package geom

import (
	"errors"
	"math"
)

func DegToRad(degree float64) float64 {
	return degree * math.Pi / 180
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
