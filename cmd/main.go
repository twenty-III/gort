package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/render"
	"github.com/twenty-III/gort/render/sampler"
	"github.com/twenty-III/gort/world"
	"github.com/twenty-III/gort/world/object"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var sceneObjects = object.NewGroup(
	object.NewSphere(0.2, geom.NewPoint3(0.4, 0.4, -0.5)),
	object.NewSphere(0.2, geom.NewPoint3(-0.4, -0.4, -0.5)),
	object.NewSphere(0.2, geom.NewPoint3(-0.4, 0.4, -0.5)),
	object.NewSphere(0.2, geom.NewPoint3(0.4, -0.4, -0.5)),
	object.NewSphere(0.5, geom.NewPoint3(0, 0, -1)),
	object.NewSphere(100, geom.NewPoint3(0, -100.5, -1)),
)

func main() {
	scene, err := world.New(
		world.WithObjects(sceneObjects),
		world.WithBackground(func(ray geom.Ray) color.Color {
			y := ray.Direction.Norm().Y
			return color.Black.Lerp(color.Violet, y)
		}),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating world: %v\n", err)
		os.Exit(1)
	}

	cam, err := camera.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating camera: %v\n", err)
		os.Exit(1)
	}

	renderer, err := render.New(
		render.WithSize(imageWidth, imageHeight),
		render.WithSampler(sampler.NewStratified(50)),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating renderer: %v\n", err)
		os.Exit(1)
	}

	img := renderer.Render(scene, cam)

	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error saving image: %v\n", err)
		os.Exit(1)
	}
}
