package camera

import (
	"fmt"
	"math"
	"os"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/object"
)

type Camera struct {
	Focus    float64
	Height   float64
	Position geom.Point3
}

func New(opts ...Option) Camera {
	c := defaultCam()
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

func (c Camera) Render(world object.Hitable, canvas Canvas) {
	dimX, dimY := canvas.Dimensions()
	width := c.Height * float64(dimX) / float64(dimY)

	viewportU := geom.NewVec3(width, 0, 0)
	viewportV := geom.NewVec3(0, -c.Height, 0)

	pixelDeltaU := viewportU.Scale(1.0 / float64(dimX))
	pixelDeltaV := viewportV.Scale(1.0 / float64(dimY))

	viewportUpperLeft := c.Position.Move(
		geom.Sum(
			geom.NewVec3(0, 0, -c.Focus),
			viewportU.Scale(-0.5),
			viewportV.Scale(-0.5),
		),
	)

	pixel00Loc := viewportUpperLeft.Move(
		geom.Sum(
			pixelDeltaU,
			pixelDeltaV,
		).Scale(0.5),
	)

	for i := range dimY {
		fmt.Fprintf(os.Stderr, "\033[2K\rRendering: %v%%", 100*(i+1)/dimY)

		for j := range dimX {
			pixelCenter := pixel00Loc.Move(
				geom.Sum(
					pixelDeltaV.Scale(float64(i)),
					pixelDeltaU.Scale(float64(j)),
				),
			)

			rayDirection := pixelCenter.Sub(c.Position)
			r := geom.NewRay(c.Position, rayDirection)

			canvas.Set(j, i, rayColor(r, world))
		}
	}
}

func rayColor(r geom.Ray, world object.Hitable) color.Color {
	// hit something
	rec, ok := world.Hit(r, geom.NewInterval(0.001, math.Inf(1)))
	if ok {
		return color.RGB(rec.Normal.X+1, rec.Normal.Y+1, rec.Normal.Z+1).Scale(0.5)
	}

	// hit nothing
	unitDir := r.Direction.Norm()
	a := 0.5 * (unitDir.Y + 1)
	return color.White.Lerp(color.Pink, a)
}

func defaultCam() Camera {
	return Camera{
		Focus:    1,
		Height:   2,
		Position: geom.NewPoint3(0, 0, 0),
	}
}
