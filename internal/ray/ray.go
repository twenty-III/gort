package ray

import "raytrac/internal/shared/geom"

type Ray struct {
	Origin    geom.Point3
	Direction geom.Vec3
}

func New(origin geom.Point3, direction geom.Vec3) Ray {
	return Ray{Origin: origin, Direction: direction}
}

func (r Ray) At(t float64) geom.Point3 {
	return r.Origin.Move(r.Direction.Scale(t))
}
