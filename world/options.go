package world

import (
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world/object"
)

type Option func(*World)

func WithObjects(objs object.Hitable) Option {
	return func(w *World) {
		w.objects = objs
	}
}

func WithBackground(bg func(ray geom.Ray) color.Color) Option {
	return func(w *World) {
		w.background = bg
	}
}
