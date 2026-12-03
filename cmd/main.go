package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/object"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var world = object.NewGroup(
	object.NewSphere(0.2, geom.NewPoint3(0, 0, -0.5)),
	object.NewSphere(0.5, geom.NewPoint3(0, 0, -1)),
	object.NewSphere(100, geom.NewPoint3(0, -100.5, -1)),
)

func main() {
	cam := camera.Camera{
		Position: geom.NewPoint3(0, 0, 0),
		Focus:    2,
		VFov:     90,
	}

	img := cam.Capture(world, imageWidth, imageHeight)

	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error saving image: %v\n", err)
		os.Exit(1)
	}
}
