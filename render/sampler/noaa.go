package sampler

import "github.com/twenty-III/gort/color"

type NoAA struct{}

func NewNoAA() NoAA {
	return NoAA{}
}

func (NoAA) Sample(x, y int, eval EvalFunc) color.Color {
	return eval(float64(x), float64(y))
}

func (NoAA) Validate() error {
	return nil
}
