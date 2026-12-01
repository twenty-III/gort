package object

import "github.com/twenty-III/gort/internal/shared/geom"

type List []Hitable

func NewList(objs ...Hitable) List {
	return objs
}

func (l *List) Add(objs ...Hitable) {
	*l = append(*l, objs...)
}

func (l List) Hit(ray geom.Ray, rayIv geom.Interval) (HitRecord, bool) {
	isHitting := false
	var closest HitRecord

	for _, o := range l {
		if rec, ok := o.Hit(ray, rayIv); ok {
			isHitting = true
			closest = rec
			rayIv.Max = rec.T
		}
	}

	return closest, isHitting
}
