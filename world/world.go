package world

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
)

type BackgroundFunc func(ray geom.Ray) color.Color

type World struct {
	objects    []Object
	background BackgroundFunc
}

func New(opts ...Option) (*World, error) {
	w := &World{
		objects: []Object{},
		background: func(geom.Ray) color.Color {
			return color.Black
		},
	}

	if err := w.Update(opts...); err != nil {
		return nil, err
	}

	return w, nil
}

func (w *World) Intersect(ray geom.Ray, rayInterval geom.Interval) (Surface, bool) {
	isHitting := false
	var closestHit Hit
	var closestMat Material

	for _, obj := range w.objects {
		if hit, ok := obj.Shape.Hit(ray, rayInterval); ok {
			closestHit = hit
			closestMat = obj.Material
			isHitting = true
			rayInterval.Max = hit.T
		}
	}

	if !isHitting {
		return Surface{}, false
	}

	return Surface{
		Hit: closestHit,
		mat: closestMat,
	}, true
}

func (w *World) Background(ray geom.Ray) color.Color {
	return w.background(ray)
}
