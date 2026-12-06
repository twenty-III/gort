package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/render"
	"github.com/twenty-III/gort/world"
	"github.com/twenty-III/gort/world/background"
	"github.com/twenty-III/gort/world/materials"
	"github.com/twenty-III/gort/world/shapes"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var sceneObjects = []world.Object{
	world.NewObject(shapes.NewSphere(geom.NewPoint3(0, 0, -1), 0.5), materials.NewLambertian(color.Orange)),
	world.NewObject(shapes.NewSphere(geom.NewPoint3(0.7, -0.3, -0.8), 0.2), materials.NewLambertian(color.Red)),
	world.NewObject(shapes.NewSphere(geom.NewPoint3(-0.7, -0.3, -0.8), 0.2), materials.NewLambertian(color.Pink)),
	world.NewObject(shapes.NewSphere(geom.NewPoint3(0, -100.5, -1), 100), materials.NewLambertian(color.Green)),
}

func main() {
	scene, err := world.New(
		world.WithObjects(sceneObjects),
		world.WithBackground(background.Gradient(color.White, color.DarkGray)),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating world: %v\n", err)
		os.Exit(1)
	}

	cam, err := camera.New(
		camera.WithVFov(25),
		camera.WithPosition(geom.NewPoint3(0, 0, 2)),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating camera: %v\n", err)
		os.Exit(1)
	}

	renderer, err := render.New(
		render.WithSize(imageWidth, imageHeight),
		render.WithSampleGrid(10),
		render.WithMaxDepth(20),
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
