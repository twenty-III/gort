package world

import "github.com/twenty-III/gort/internal/geom"

type Shape interface {
	Hit(r geom.Ray, rayInterval geom.Interval) (Hit, bool)
}
