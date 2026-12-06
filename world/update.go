package world

import (
	"errors"
	"fmt"
)

func (w *World) Update(opts ...Option) error {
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
	if w.objects == nil {
		return errors.New("world objects cannot be nil")
	}

	if w.background == nil {
		return errors.New("world background cannot be nil")
	}

	for i, obj := range w.objects {
		if err := obj.Validate(); err != nil {
			return fmt.Errorf("world object %d: %w", i, err)
		}
	}

	return nil
}
