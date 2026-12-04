package object

import (
	"fmt"

	"github.com/twenty-III/gort/geom"
)

type Group []Hitable

func NewGroup(objs ...Hitable) Group {
	return objs
}

func (g Group) Validate() error {
	for i, obj := range g {
		if err := obj.Validate(); err != nil {
			return fmt.Errorf("group object %d: %w", i, err)
		}
	}
	return nil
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
