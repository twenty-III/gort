package world

import "github.com/twenty-III/gort/geom"

type Shape interface {
	Hit(ray geom.Ray, rayInterval geom.Interval) (Hit, bool)
	Validate() error
}
