package random

import (
	"math/rand/v2"
	"sync/atomic"
)

var nextSeed atomic.Uint64

type RNG struct {
	pcg rand.PCG
}

func New() RNG {
	s := nextSeed.Add(1)
	h1 := mix64(s * 0x9e3779b97f4a7c15)
	h2 := mix64(h1 ^ 0x94d049bb133111eb)
	var r RNG
	r.pcg.Seed(h1, h2)
	return r
}

func (r *RNG) Float64() float64 {
	return float64(r.pcg.Uint64()>>11) * (1.0 / (1 << 53))
}

func (r *RNG) RangeFloat64(min, max float64) float64 {
	return min + (max-min)*r.Float64()
}

func mix64(z uint64) uint64 {
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
