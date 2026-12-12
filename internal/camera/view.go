package camera

import (
	"github.com/twenty-III/gort/internal/geom"
)

type View struct {
	origin  geom.Point3
	pixel00 geom.Point3
	pixelDx geom.Vec3
	pixelDy geom.Vec3
}

func (v *View) Ray(ox, oy float64) geom.Ray {
	loc := v.pixel00.Move(
		v.pixelDx.Scale(ox).Add(v.pixelDy.Scale(oy)),
	)
	return geom.NewRay(v.origin, loc.Sub(v.origin))
}
