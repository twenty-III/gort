package main

import (
	"fmt"
	"os"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/color"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/render"
	"github.com/twenty-III/gort/internal/world"
	"github.com/twenty-III/gort/internal/world/background"
	"github.com/twenty-III/gort/internal/world/material"
	"github.com/twenty-III/gort/internal/world/shape"
)

const (
	imageWidth  = 1920
	imageHeight = 1080
	imagePath   = "out/image.png"
)

var sceneObjects = []world.Object{
	world.NewObject(shape.NewSphere(geom.P3(0, 0, -1), 0.5), material.NewDielectric(1.5)),
	world.NewObject(shape.NewSphere(geom.P3(0, 0, -1), 0.4), material.NewDielectric(1/1.5)),
	world.NewObject(shape.NewSphere(geom.P3(0.7, -0.3, -0.8), 0.2), material.NewLambertian(color.Teal)),
	world.NewObject(shape.NewSphere(geom.P3(-0.7, -0.3, -0.8), 0.2), material.NewLambertian(color.Cyan)),
	world.NewObject(shape.NewSphere(geom.P3(0, -100.5, -1), 100), material.NewLambertian(color.DarkGray)),
}

func main() {
	scene := world.New(
		world.WithObjects(sceneObjects),
		world.WithBackground(background.Gradient(color.SkyBlue, color.Red)),
	)

	cam := camera.New(
		camera.WithVFov(25),
		camera.WithPosition(geom.P3(0, 0, 2)),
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
