package sampler

import (
	"errors"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/random"
)

type Random struct {
	samples int
}

func NewRandom(samples int) Random {
	return Random{samples: samples}
}

func (r Random) Sample(x, y int, eval EvalFunc) color.Color {
	rng := random.New()
	sum := color.Black

	for range r.samples {
		ox := float64(x) - 0.5 + rng.Float64()
		oy := float64(y) - 0.5 + rng.Float64()
		sum = sum.Add(eval(ox, oy))
	}

	return sum.Scale(1 / float64(r.samples))
}

func (r Random) Validate() error {
	if r.samples < 1 {
		return errors.New("random samples must be >= 1")
	}

	return nil
}
