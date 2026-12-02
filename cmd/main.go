package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/canvas"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/object"
	"github.com/twenty-III/gort/scene"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var world = scene.New(
	object.NewSphere(0.2, geom.Pt(0, 0, -0.5)),
	object.NewSphere(0.5, geom.Pt(0, 0, -1)),
	object.NewSphere(100, geom.Pt(0, -100.5, -1)),
)

func main() {
	img := canvas.Img(imageWidth, imageHeight)

	cam := camera.New(
		camera.WithFocus(4),
		camera.WithHeight(3),
	)

	cam.Render(world, img)

	fmt.Fprint(os.Stderr, "\nSaving image\n")
	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error while saving image: %v\n", err)
		return
	}

	fmt.Fprint(os.Stderr, "Done\n")
}
