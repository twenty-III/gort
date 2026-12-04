package sampler

import (
	"errors"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/random"
)

type Jittered struct {
	grid int
}

func NewJittered(grid int) Jittered {
	return Jittered{grid: grid}
}

func (j Jittered) Sample(x, y int, eval EvalFunc) color.Color {
	rng := random.New()
	inv := 1 / float64(j.grid)
	sum := color.Black

	for sy := range j.grid {
		for sx := range j.grid {
			ox := float64(x) - 0.5 + (float64(sx)+rng.Float64())*inv
			oy := float64(y) - 0.5 + (float64(sy)+rng.Float64())*inv
			sum = sum.Add(eval(ox, oy))
		}
	}

	return sum.Scale(inv * inv)
}

func (j Jittered) Validate() error {
	if j.grid < 1 {
		return errors.New("jittered grid must be >= 1")
	}

	return nil
}
