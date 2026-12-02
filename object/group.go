package object

import "github.com/twenty-III/gort/geom"

type Group []Hitable

func NewGroup(objs ...Hitable) Group {
	return objs
}

func (g *Group) Add(objs ...Hitable) {
	*g = append(*g, objs...)
}

func (g Group) Hit(ray geom.Ray, rayInterval geom.Interval) (HitRecord, bool) {
	isHitting := false
	var closest HitRecord

	for _, o := range g {
		if rec, ok := o.Hit(ray, rayInterval); ok {
			isHitting = true
			closest = rec
			rayInterval.Max = rec.T
		}
	}

	return closest, isHitting
}
