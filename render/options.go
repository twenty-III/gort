package render

type Option func(*Render)

type ProgressFunc func(done, total int)

func WithSize(width, height int) Option {
	return func(r *Render) {
		r.width = width
		r.height = height
	}
}

func WithSampleGrid(n int) Option {
	return func(r *Render) {
		r.sampleGrid = n
	}
}

func WithMaxDepth(d int) Option {
	return func(r *Render) {
		r.maxDepth = d
	}
}

func WithWorkers(w int) Option {
	return func(r *Render) {
		r.workers = w
	}
}
