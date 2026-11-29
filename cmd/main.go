package main

import (
	"fmt"
	"math"
	"os"
	"raytrac/internal/canvas"
	"raytrac/internal/ray"
	"raytrac/internal/shared/color"
	"raytrac/internal/shared/geom"
)

const (
	image_width  = 16 * 50
	image_height = 9 * 50
	image_path   = "out/image.png"
)

func main() {
	focal_len := 1.0
	viewport_height := 2.0
	viewport_width := viewport_height * (float64(image_width) / float64(image_height))
	camera_center := geom.Pt(0, 0, 0)

	viewport_u := geom.Vec(viewport_width, 0, 0)
	viewport_v := geom.Vec(0, -viewport_height, 0)

	pixel_delta_u := viewport_u.Scale(1.0 / image_width)
	pixel_delta_v := viewport_v.Scale(1.0 / image_height)

	viewport_upper_left := camera_center.Move(
		geom.Sum(
			geom.Vec(0, 0, -focal_len),
			viewport_u.Scale(-0.5),
			viewport_v.Scale(-0.5),
		),
	)

	pixel00_loc := viewport_upper_left.Move(
		geom.Sum(
			pixel_delta_u,
			pixel_delta_v,
		).Scale(0.5),
	)

	img := canvas.New(image_width, image_height)

	for i := range image_height {
		fmt.Fprintf(os.Stderr, "\033[2K\rLine remaining: %v", image_height-i)

		for j := range image_width {
			pixel_center := pixel00_loc.Move(
				geom.Sum(
					pixel_delta_v.Scale(float64(i)),
					pixel_delta_u.Scale(float64(j)),
				),
			)
			ray_direction := pixel_center.Sub(camera_center)
			r := ray.New(camera_center, ray_direction)

			img.Set(j, i, rayColor(r))
		}
	}

	if err := img.Save(image_path); err != nil {
		fmt.Fprintf(os.Stderr, "error while saving image: %v\n", err)
		return
	}

	fmt.Fprint(os.Stderr, "\033[2K\rDone\n")
}

func hit_sphere(center geom.Point3, radius float64, r ray.Ray) float64 {
	oc := center.Sub(r.Origin)

	a := r.Direction.Dot(r.Direction)
	b := r.Direction.Scale(-2).Dot(oc)
	c := oc.Dot(oc) - radius*radius

	des := b*b - 4*a*c

	if des < 0 {
		return -1
	}

	return (-b - math.Sqrt(des)) / (2 * a)
}

func rayColor(r ray.Ray) color.Color {
	t := hit_sphere(geom.Pt(0, 0, -1), 0.5, r)
	if t >= 0 {
		n := r.At(t).Sub(geom.Pt(0, 0, -1)).Norm()
		return color.New(n.X+1, n.Y+1, n.Z+1).Scale(0.5)
	}

	unit_dir := r.Direction.Norm()
	a := 0.5 * (unit_dir.Y + 1)
	return color.New(1, 1, 1).Lerp(color.New(0.5, 0.7, 1), a)
}
