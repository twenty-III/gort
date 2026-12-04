package random

import "sync/atomic"

var state atomic.Uint64

func Float64() float64 {
	s := state.Add(1)
	u := mix64(s * 0x9e3779b97f4a7c15)
	return float64(u>>11) * (1.0 / (1 << 53))
}

func RangeFloat64(min, max float64) float64 {
	return min + (max-min)*Float64()
}

func mix64(z uint64) uint64 {
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
