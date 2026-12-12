package geom

import "math"

var (
	FwdIv   = Iv(0, math.Inf(1))
	EmptyIv = Iv(math.Inf(1), math.Inf(-1))
)

type Interval struct {
	Mn, Mx float64
}

func Iv(mn, mx float64) Interval {
	return Interval{mn, mx}
}

func (i Interval) Contains(x float64) bool {
	return i.Mn <= x && x <= i.Mx
}

func (i Interval) Surrounds(x float64) bool {
	return i.Mn < x && x < i.Mx
}

func (i Interval) Size() float64 {
	return max(0, i.Mx-i.Mn)
}
