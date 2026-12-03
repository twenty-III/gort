package sampler

import "github.com/twenty-III/gort/color"

type EvalFunc func(ox, oy float64) color.Color

type Sampler interface {
	Sample(x, y int, eval EvalFunc) color.Color
	Validate() error
}
