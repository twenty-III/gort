package camera

import "github.com/twenty-III/gort/color"

type Canvas interface {
	Dim() (width int, height int)
	Set(x, y int, c color.Color)
}
