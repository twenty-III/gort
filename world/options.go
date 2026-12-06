package world

import (
	"github.com/twenty-III/gort/world/background"
	"github.com/twenty-III/gort/world/object"
)

type Option func(*World)

func WithObjects(objs []object.Hitable) Option {
	return func(w *World) {
		w.objects = objs
	}
}

func WithBackground(bg background.BackgroundFunc) Option {
	return func(w *World) {
		w.background = bg
	}
}
