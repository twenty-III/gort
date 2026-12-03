package render

type Option func(*Render)

func WithSize(width, height int) Option {
	return func(r *Render) {
		r.width = width
		r.height = height
	}
}

func WithSamples(samples int) Option {
	return func(r *Render) {
		r.samples = samples
	}
}
