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
	"github.com/twenty-III/gort/world/material"
	"github.com/twenty-III/gort/world/shape"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var sceneObjects = []world.Object{
	world.NewObject(shape.NewSphere(geom.NewPoint3(0, 0, -1), 0.5), material.NewLambertian(color.Gray)),
	world.NewObject(shape.NewSphere(geom.NewPoint3(0.7, -0.3, -0.8), 0.2), material.NewDielectric(1/1.33)),
	world.NewObject(shape.NewSphere(geom.NewPoint3(-0.7, -0.3, -0.8), 0.2), material.NewDielectric(1/1.33)),
	world.NewObject(shape.NewSphere(geom.NewPoint3(0, -100.5, -1), 100), material.NewLambertian(color.DarkGray)),
}

func main() {
	scene := world.New(
		world.WithObjects(sceneObjects),
		world.WithBackground(background.Gradient(color.SkyBlue, color.Red)),
	)

	cam := camera.New(
		camera.WithVFov(25),
		camera.WithPosition(geom.NewPoint3(0, 0, 2)),
	)

	renderer := render.New(
		render.WithSize(imageWidth, imageHeight),
		render.WithSampleGrid(10),
		render.WithMaxDepth(20),
	)

	img := renderer.Render(scene, cam)

	if err := img.Save(imagePath); err != nil {
		fmt.Fprintf(os.Stderr, "error saving image: %v\n", err)
		os.Exit(1)
	}
}
