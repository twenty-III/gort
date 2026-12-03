package object

import "github.com/twenty-III/gort/geom"

type Group []Hitable

func NewGroup(objs ...Hitable) Group {
	return objs
}

func (g Group) Hit(ray geom.Ray, rayInterval geom.Interval) (HitRecord, bool) {
	isHitting := false
	var closest HitRecord

	for _, gi := range g {
		if rec, ok := gi.Hit(ray, rayInterval); ok {
			closest = rec
			isHitting = true
			rayInterval.Max = rec.T
		}
	}

	return closest, isHitting
}
