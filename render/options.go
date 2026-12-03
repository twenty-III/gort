package render

type Option func(*Render)

func WithSize(width, height int) Option {
	return func(r *Render) {
		r.width = width
		r.height = height
	}
}

func WithStrat(strat int) Option {
	return func(r *Render) {
		r.strat = strat
	}
}
