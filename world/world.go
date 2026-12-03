package world

import (
	"errors"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world/object"
)

type World struct {
	objects    object.Hitable
	background func(ray geom.Ray) color.Color
}

func New(opts ...Option) (*World, error) {
	w := &World{
		objects:    object.Group{},
		background: func(geom.Ray) color.Color { return color.Black },
	}
	if err := w.Update(opts...); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *World) Update(opts ...Option) error {
	if w == nil {
		return errors.New("world cannot be nil")
	}

	next := *w
	for _, opt := range opts {
		if opt != nil {
			opt(&next)
		}
	}

	if err := next.validate(); err != nil {
		return err
	}

	*w = next

	return nil
}

func (w *World) Hit(ray geom.Ray, rayInterval geom.Interval) (object.HitRecord, bool) {
	if w == nil || w.objects == nil {
		return object.HitRecord{}, false
	}
	return w.objects.Hit(ray, rayInterval)
}

func (w *World) Background(ray geom.Ray) color.Color {
	if w == nil || w.background == nil {
		return color.Black
	}
	return w.background(ray)
}

func (w *World) validate() error {
	if w == nil {
		return errors.New("world cannot be nil")
	}
	if w.objects == nil {
		return errors.New("world objects cannot be nil")
	}
	if w.background == nil {
		return errors.New("world background cannot be nil")
	}
	return nil
}
