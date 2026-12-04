package render

import "github.com/twenty-III/gort/render/sampler"

type Option func(*Render)

func WithSize(width, height int) Option {
	return func(r *Render) {
		r.width = width
		r.height = height
	}
}

func WithSampler(s sampler.Sampler) Option {
	return func(r *Render) {
		r.sampler = s
	}
}

func WithProgress(fn func(done, total int)) Option {
	return func(r *Render) {
		r.onProgress = fn
	}
}

func WithWorkers(n int) Option {
	return func(r *Render) {
		r.workers = n
	}
}

func WithMaxDepth(d int) Option {
	return func(r *Render) {
		r.maxDepth = d
	}
}
