package camera

import "github.com/twenty-III/gort/color"

type Canvas interface {
	Dimensions() (width int, height int)
	Set(x, y int, c color.Color)
}
