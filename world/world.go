package world

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world/background"
	"github.com/twenty-III/gort/world/object"
)

type World struct {
	objects    []object.Hitable
	background background.BackgroundFunc
}

func New(opts ...Option) (*World, error) {
	w := &World{
		objects:    []object.Hitable{},
		background: background.Solid(color.Black),
	}

	if err := w.Update(opts...); err != nil {
		return nil, err
	}

	return w, nil
}

func (w *World) Hit(ray geom.Ray, rayInterval geom.Interval) (object.HitRecord, bool) {
	isHitting := false
	var closest object.HitRecord

	for _, gi := range w.objects {
		if rec, ok := gi.Hit(ray, rayInterval); ok {
			closest = rec
			isHitting = true
			rayInterval.Max = rec.T
		}
	}

	return closest, isHitting
}

func (w *World) Background(ray geom.Ray) color.Color {
	return w.background(ray)
}
