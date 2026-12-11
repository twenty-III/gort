package world

import "github.com/twenty-III/gort/geom"

type Shape interface {
	Hit(r geom.Ray, rayInterval geom.Interval) (Hit, bool)
}
