package camera

import "github.com/twenty-III/gort/domain/color"

type Canvas interface {
	Dim() (width int, height int)
	Set(x, y int, c color.Color)
}
