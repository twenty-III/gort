package scene

import "github.com/twenty-III/gort/geom"

type Scene []Object

func New(objs ...Object) Scene {
	return objs
}

func (s *Scene) Add(objs ...Object) {
	*s = append(*s, objs...)
}

func (s Scene) Hit(ray geom.Ray, rayIv geom.Interval) (HitRecord, bool) {
	isHitting := false
	var closest HitRecord

	for _, o := range s {
		if rec, ok := o.Hit(ray, rayIv); ok {
			isHitting = true
			closest = rec
			rayIv.Max = rec.T
		}
	}

	return closest, isHitting
}
