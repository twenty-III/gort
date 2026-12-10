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

func New(opts ...Option) *World {
	w := &World{
		objects: []Object{},
		background: func(geom.Ray) color.Color {
			return color.Black
		},
	}

	w.Update(opts...)

	return w
}

func (w *World) Update(opts ...Option) {
	for _, opt := range opts {
		opt(w)
	}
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
