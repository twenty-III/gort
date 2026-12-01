package main

import (
	"fmt"
	"math"
	"os"

	"github.com/twenty-III/gort/internal/canvas"
	"github.com/twenty-III/gort/internal/object"
	"github.com/twenty-III/gort/internal/shared/color"
	"github.com/twenty-III/gort/internal/shared/geom"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var world = object.NewList(
	object.Sph(0.5, geom.Pt(0, 0, -1)),
	object.Sph(100, geom.Pt(0, -100.5, -1)),
)

func main() {
	focalLen := 1.0
	viewportHeight := 2.0
	viewportWidth := viewportHeight * (float64(imageWidth) / float64(imageHeight))
	cameraCenter := geom.Pt(0, 0, 0)

	viewportU := geom.Vec(viewportWidth, 0, 0)
	viewportV := geom.Vec(0, -viewportHeight, 0)

	pixelDeltaU := viewportU.Scale(1.0 / imageWidth)
	pixelDeltaV := viewportV.Scale(1.0 / imageHeight)

	viewportUpperLeft := cameraCenter.Move(
		geom.Sum(
			geom.Vec(0, 0, -focalLen),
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

	img := canvas.New(imageWidth, imageHeight)

	for i := range imageHeight {
		fmt.Fprintf(os.Stderr, "\033[2K\rRendering: %v%%", 100*(i+1)/imageHeight)

		for j := range imageWidth {
			pixelCenter := pixel00Loc.Move(
				geom.Sum(
					pixelDeltaV.Scale(float64(i)),
					pixelDeltaU.Scale(float64(j)),
				),
			)

			rayDirection := pixelCenter.Sub(cameraCenter)
			r := geom.Cast(cameraCenter, rayDirection)

			img.Set(j, i, rayColor(r))
		}
	}

	fmt.Fprint(os.Stderr, "\nSaving image\n")
	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error while saving image: %v\n", err)
		return
	}

	fmt.Fprint(os.Stderr, "Done\n")
}

func rayColor(r geom.Ray) color.Color {
	rec, ok := world.Hit(r, geom.Iv(0.001, math.Inf(1)))
	if ok {
		return color.RGB(rec.Normal.X+1, rec.Normal.Y+1, rec.Normal.Z+1).Scale(0.5)
	}

	unitDir := r.Direction.Norm()
	a := 0.5 * (unitDir.Y + 1)
	return color.RGB(1, 1, 1).Lerp(color.RGB(0.5, 0.7, 1), a)
}
