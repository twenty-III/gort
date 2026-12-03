package camera

import (
	"github.com/twenty-III/gort/geom"
)

type viewport struct {
	pixel00 geom.Point3
	pixelDx geom.Vec3
	pixelDy geom.Vec3
}

func (vp viewport) ray(origin geom.Point3, ox, oy float64) geom.Ray {
	loc := vp.pixel00.Move(
		vp.pixelDx.Scale(ox).Add(vp.pixelDy.Scale(oy)),
	)

	return geom.NewRay(origin, loc.Sub(origin))
}
