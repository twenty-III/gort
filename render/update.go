package render

import "errors"

func (r *Render) Update(opts ...Option) error {
	next := *r

	for _, opt := range opts {
		opt(&next)
	}

	if err := next.validate(); err != nil {
		return err
	}

	*r = next

	return nil
}

func (r *Render) validate() error {
	if r.width <= 0 || r.height <= 0 {
		return errors.New("render size must be > 0")
	}

	if r.sampleGrid < 1 {
		return errors.New("sample grid must be >= 1")
	}

	if r.maxDepth <= 0 {
		return errors.New("max depth must be > 0")
	}

	if r.workers <= 0 {
		return errors.New("workers must be > 0")
	}

	return nil
}
