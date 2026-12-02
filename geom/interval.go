package geom

import "math"

var (
	EmptyIv = Interval{math.Inf(1), math.Inf(-1)}
	AllIv   = Interval{math.Inf(-1), math.Inf(1)}
)

type Interval struct {
	Min, Max float64
}

func NewInterval(mn, mx float64) Interval {
	return Interval{mn, mx}
}

func (i Interval) Contains(x float64) bool {
	return i.Min <= x && x <= i.Max
}

func (i Interval) Surrounds(x float64) bool {
	return i.Min < x && x < i.Max
}
