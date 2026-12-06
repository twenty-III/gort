package world

type Option func(*World)

func WithObjects(objs []Object) Option {
	return func(w *World) {
		w.objects = objs
	}
}

func WithBackground(bg BackgroundFunc) Option {
	return func(w *World) {
		w.background = bg
	}
}
