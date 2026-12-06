package world

import (
	"errors"
	"slices"
)

func (w *World) Update(opts ...Option) error {
	if w == nil {
		return errors.New("world cannot be nil")
	}

	next := *w
	for _, opt := range opts {
		opt(&next)
	}

	if err := next.validate(); err != nil {
		return err
	}

	*w = next

	return nil
}

func (w *World) validate() error {
	if w.objects == nil || slices.Contains(w.objects, nil) {
		return errors.New("world objects cannot be nil")
	}

	if w.background == nil {
		return errors.New("world background cannot be nil")
	}

	return nil
}
