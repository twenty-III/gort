package sampler

import (
	"errors"

	"github.com/twenty-III/gort/color"
)

type Stratified struct {
	grid int
}

func NewStratified(grid int) Stratified {
	return Stratified{grid: grid}
}

func (s Stratified) Sample(x, y int, eval EvalFunc) color.Color {
	inv := 1 / float64(s.grid)
	sum := color.Black

	for sy := range s.grid {
		for sx := range s.grid {
			ox := float64(x) - 0.5 + (float64(sx)+0.5)*inv
			oy := float64(y) - 0.5 + (float64(sy)+0.5)*inv
			sum = sum.Add(eval(ox, oy))
		}
	}

	return sum.Scale(inv * inv)
}

func (s Stratified) Validate() error {
	if s.grid < 1 {
		return errors.New("stratified grid must be >= 1")
	}

	return nil
}
