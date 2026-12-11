package camera

import (
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
)

type View struct {
	origin  geom.Point3
	pixel00 geom.Point3
	pixelDx geom.Vec3
	pixelDy geom.Vec3
}

func (v *View) Ray(ox, oy float64) ray.Ray {
	loc := v.pixel00.Move(
		v.pixelDx.Scale(ox).Add(v.pixelDy.Scale(oy)),
	)
	return ray.New(v.origin, loc.Sub(v.origin))
}
