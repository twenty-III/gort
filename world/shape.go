package world

import (
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/ray"
)

type Shape interface {
	Hit(r ray.Ray, rayInterval geom.Interval) (Hit, bool)
}
